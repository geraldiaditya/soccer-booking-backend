// @title Soccer Booking Backend API
// @version 1.0
// @description Monolith API for the soccer booking backend
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/didip/tollbooth"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"soccer-booking-backend/config"
	fieldcontrollers "soccer-booking-backend/internal/field/controller"
	fieldroutes "soccer-booking-backend/internal/field/controller/routes"
	fieldmodels "soccer-booking-backend/internal/field/domain/models"
	fieldrepositories "soccer-booking-backend/internal/field/repository"
	fieldservices "soccer-booking-backend/internal/field/service"
	ordercontrollers "soccer-booking-backend/internal/order/controller/http"
	orderkafka "soccer-booking-backend/internal/order/controller/kafka"
	orderkafkaconfig "soccer-booking-backend/internal/order/controller/kafka/config"
	orderroutes "soccer-booking-backend/internal/order/controller/routes"
	ordermodels "soccer-booking-backend/internal/order/domain/models"
	orderrepositories "soccer-booking-backend/internal/order/repository"
	orderservices "soccer-booking-backend/internal/order/service"
	midtransclients "soccer-booking-backend/internal/payment/client/midtrans"
	paymentcontrollers "soccer-booking-backend/internal/payment/controller/http"
	paymentkafka "soccer-booking-backend/internal/payment/controller/kafka"
	paymentroutes "soccer-booking-backend/internal/payment/controller/routes"
	paymentmodels "soccer-booking-backend/internal/payment/domain/models"
	paymentrepositories "soccer-booking-backend/internal/payment/repository"
	paymentservices "soccer-booking-backend/internal/payment/service"
	sharedcommon "soccer-booking-backend/internal/shared/common"
	sharedgcs "soccer-booking-backend/internal/shared/common/gcs"
	sharedconstants "soccer-booking-backend/internal/shared/constants"
	sharedkafka "soccer-booking-backend/internal/shared/kafka"
	sharedmiddlewares "soccer-booking-backend/internal/shared/middlewares"
	usercontrollers "soccer-booking-backend/internal/user/controller"
	userroutes "soccer-booking-backend/internal/user/controller/routes"
	usermodels "soccer-booking-backend/internal/user/domain/models"
	userrepositories "soccer-booking-backend/internal/user/repository"
	userseeders "soccer-booking-backend/internal/user/repository/seeders"
	userservices "soccer-booking-backend/internal/user/service"
	userservice "soccer-booking-backend/internal/user/service/user"
	"soccer-booking-backend/pkg/database"
	"soccer-booking-backend/pkg/response"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	docs "soccer-booking-backend/docs"
)

func main() {
	if err := run(); err != nil {
		logrus.Fatal(err)
	}
}

type userMiddlewareAdapter struct {
	svc userservice.IUserService
}

func (a userMiddlewareAdapter) GetUserLogin(ctx context.Context) (*sharedcommon.UserResponse, error) {
	user, err := a.svc.GetUserLogin(ctx)
	if err != nil {
		return nil, err
	}
	return &sharedcommon.UserResponse{
		UUID:        user.UUID,
		Name:        user.Name,
		Username:    user.Username,
		Email:       user.Email,
		Role:        user.Role,
		PhoneNumber: user.PhoneNumber,
	}, nil
}

func run() (err error) {
	config.Init()
	configureGinMode(config.Config.AppEnv)

	baseCtx := context.Background()
	var (
		sqlDB          *sql.DB
		paymentKafka   paymentkafka.IKafkaRegistry
		consumerRunner *sharedkafka.ConsumerRunner
		consumerCtx    context.Context
		consumerCancel context.CancelFunc
	)

	cleanup := func() {
		if consumerCancel != nil {
			consumerCancel()
		}
		if consumerRunner != nil {
			if stopErr := consumerRunner.Stop(); stopErr != nil {
				logrus.WithError(stopErr).Warn("failed to stop kafka consumer")
			}
		}
		if paymentKafka != nil {
			if closeErr := paymentKafka.Close(); closeErr != nil {
				logrus.WithError(closeErr).Warn("failed to close payment kafka producer")
			}
		}
		if sqlDB != nil {
			if closeErr := sqlDB.Close(); closeErr != nil {
				logrus.WithError(closeErr).Warn("failed to close database")
			}
		}
		if closeErr := database.CloseRedis(); closeErr != nil {
			logrus.WithError(closeErr).Warn("failed to close redis")
		}
	}
	defer cleanup()

	db, err := database.InitDatabase(database.PostgresConfig{
		Host:                  config.Config.Database.Host,
		Port:                  config.Config.Database.Port,
		Username:              config.Config.Database.Username,
		Password:              config.Config.Database.Password,
		Name:                  config.Config.Database.Name,
		SSLMode:               config.Config.Database.SSLMode,
		AppEnv:                config.Config.AppEnv,
		MaxOpenConnection:     config.Config.Database.MaxOpenConnection,
		MaxLifetimeConnection: config.Config.Database.MaxLifetimeConnection,
		MaxIdleConnection:     config.Config.Database.MaxIdleConnection,
		MaxIdleTime:           config.Config.Database.MaxIdleTime,
	})
	if err != nil {
		return fmt.Errorf("init database: %w", err)
	}

	sqlDB, err = db.DB()
	if err != nil {
		return fmt.Errorf("get sql db handle: %w", err)
	}

	if err := database.InitRedis(baseCtx, database.RedisConfig{
		Host:     config.Config.Redis.Host,
		Port:     config.Config.Redis.Port,
		Password: config.Config.Redis.Password,
		DB:       config.Config.Redis.DB,
	}); err != nil {
		return fmt.Errorf("init redis: %w", err)
	}

	if err := autoMigrate(db); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	userseeders.NewSeederRegistry(db).Run()

	gcsClient := sharedgcs.NewGSClient(sharedgcs.ServiceAccountKeyJson{
		Type:                    config.Config.GCS.Type,
		ProjectID:               config.Config.GCS.ProjectID,
		PrivateKeyID:            config.Config.GCS.PrivateKeyID,
		PrivateKey:              config.Config.GCS.PrivateKey,
		ClientEmail:             config.Config.GCS.ClientEmail,
		ClientID:                config.Config.GCS.ClientID,
		AuthURI:                 config.Config.GCS.AuthURI,
		TokenURI:                config.Config.GCS.TokenURI,
		AuthProviderX509CertURL: config.Config.GCS.AuthProviderX509CertURL,
		ClientX509CertURL:       config.Config.GCS.ClientX509CertURL,
		UniverseDomain:          config.Config.GCS.UniverseDomain,
	}, config.Config.GCS.BucketName)

	userRepoRegistry := userrepositories.NewRepositoryRegistry(db)
	userServiceRegistry := userservices.NewServiceRegistry(userRepoRegistry)
	userControllerRegistry := usercontrollers.NewControllerRegistry(userServiceRegistry)

	fieldRepoRegistry := fieldrepositories.NewRepositoryRegistry(db)
	fieldServiceRegistry := fieldservices.NewServiceRegistry(fieldRepoRegistry, gcsClient)
	fieldControllerRegistry := fieldcontrollers.NewControllerRegistry(fieldServiceRegistry)

	paymentRepoRegistry := paymentrepositories.NewRepositoryRegistry(db)
	paymentKafka, err = paymentkafka.NewKafkaRegistry(config.Config.Kafka.Brokers, config.Config.Kafka.MaxRetry)
	if err != nil {
		return fmt.Errorf("init payment kafka producer: %w", err)
	}
	paymentServiceRegistry := paymentservices.NewServiceRegistry(
		paymentRepoRegistry,
		gcsClient,
		paymentKafka,
		midtransclients.NewMidTransClient(config.Config.Midtrans.ServerKey, config.Config.Midtrans.IsProduction),
	)
	paymentControllerRegistry := paymentcontrollers.NewControllerRegistry(paymentServiceRegistry)

	orderRepoRegistry := orderrepositories.NewRepositoryRegistry(db)
	orderServiceRegistry := orderservices.NewServiceRegistry(
		orderRepoRegistry,
		userServiceRegistry.GetUser(),
		fieldServiceRegistry.GetFieldSchedule(),
		paymentServiceRegistry.GetPayment(),
	)
	orderControllerRegistry := ordercontrollers.NewControllerRegistry(orderServiceRegistry)

	router := gin.New()
	docs.SwaggerInfo.BasePath = "/api"
	router.Use(
		sharedmiddlewares.RequestLogger(),
		sharedmiddlewares.HandlePanic(),
		sharedmiddlewares.ErrorHandler(),
		sharedmiddlewares.SecurityHeaders(),
		sharedmiddlewares.CORS(),
		sharedmiddlewares.RateLimiter(tollbooth.NewLimiter(config.Config.RateLimiterMaxRequest, nil)),
	)
	registerHealthRoutes(router, db)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")
	userMiddleware := userMiddlewareAdapter{svc: userServiceRegistry.GetUser()}
	userroutes.NewRouteRegistry(userControllerRegistry, api.Group("/users")).Serve()
	fieldroutes.NewRouteRegistry(api.Group("/fields"), fieldControllerRegistry, userMiddleware).Serve()
	paymentroutes.NewRouteRegistry(api.Group("/payments"), paymentControllerRegistry, userMiddleware).Serve()
	orderroutes.NewRouteRegistry(api.Group("/orders"), orderControllerRegistry, userMiddleware).Serve()

	consumerRunner, err = orderkafkaconfig.NewConsumerRunner()
	if err != nil {
		return fmt.Errorf("init kafka consumer runner: %w", err)
	}
	consumerGroup := orderkafkaconfig.NewConsumerGroup()
	orderKafkaRegistry := orderkafka.NewKafkaRegistry(orderServiceRegistry)
	orderKafkaConsumer := orderkafkaconfig.NewKafkaConsumer(consumerGroup, orderKafkaRegistry)
	orderKafkaConsumer.Register()
	consumerCtx, consumerCancel = context.WithCancel(context.Background())

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", config.Config.Port),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	runErrCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := consumerRunner.Start(consumerCtx); err != nil && !errors.Is(err, context.Canceled) {
			runErrCh <- fmt.Errorf("kafka consumer: %w", err)
		}
	}()
	go func() {
		defer wg.Done()
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			runErrCh <- fmt.Errorf("http server: %w", err)
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case <-sigCtx.Done():
		logrus.Info("shutdown signal received")
	case err = <-runErrCh:
		if err != nil {
			logrus.WithError(err).Error("runtime error")
		}
	}

	consumerCancel()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()
	if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil && !errors.Is(shutdownErr, context.Canceled) {
		logrus.WithError(shutdownErr).Warn("graceful http shutdown failed")
	}
	if stopErr := consumerRunner.Stop(); stopErr != nil {
		logrus.WithError(stopErr).Warn("failed to stop consumer group")
	}
	wg.Wait()

	if err != nil {
		return err
	}
	return nil
}

func configureGinMode(appEnv string) {
	switch appEnv {
	case "production", "prod":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
}

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&usermodels.Role{},
		&usermodels.User{},
		&fieldmodels.Field{},
		&fieldmodels.Time{},
		&fieldmodels.FieldSchedule{},
		&paymentmodels.Payment{},
		&paymentmodels.PaymentHistory{},
		&ordermodels.Order{},
		&ordermodels.OrderField{},
		&ordermodels.OrderHistory{},
	)
}

func registerHealthRoutes(router *gin.Engine, db *gorm.DB) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Response{
			Status:  sharedconstants.Success,
			Message: "healthy",
		})
	})

	router.GET("/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, response.Response{
				Status:  sharedconstants.Error,
				Message: "database connection error",
			})
			return
		}
		if err = sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, response.Response{
				Status:  sharedconstants.Error,
				Message: "database ping error",
			})
			return
		}
		if database.RedisClient != nil {
			if err = database.RedisClient.Ping(c.Request.Context()).Err(); err != nil {
				c.JSON(http.StatusServiceUnavailable, response.Response{
					Status:  sharedconstants.Error,
					Message: "redis ping error",
				})
				return
			}
		}
		c.JSON(http.StatusOK, response.Response{
			Status:  sharedconstants.Success,
			Message: "ready",
		})
	})
}
