package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var Config AppConfig

type AppConfig struct {
	Port                  int
	AppName               string
	AppEnv                string
	SignatureKey          string
	Timezone              string
	Database              Database
	Redis                 Redis
	RateLimiterMaxRequest float64
	RateLimiterTimeSecond float64
	JwtSecretKey          string
	JwtExpirationTime     int
	Kafka                 Kafka
	Midtrans              Midtrans
	GCS                   GCS
	AllowedOrigins        []string
}

type Database struct {
	Host                  string
	Port                  int
	Name                  string
	Username              string
	Password              string
	SSLMode               string
	MaxOpenConnection     int
	MaxLifetimeConnection int
	MaxIdleConnection     int
	MaxIdleTime           int
}

type Redis struct {
	Host      string
	Port      int
	Password  string
	DB        int
	KeyPrefix string
}

type Kafka struct {
	Brokers               []string
	TimeoutInMs           int
	MaxRetry              int
	MaxWaitTimeInMs       int
	MaxProcessingTimeInMs int
	BackoffTimeInMs       int
	GroupID               string
	Topic                 string
	Topics                []string
	TopicOrderCreated     string
	TopicPaymentCallback  string
}

type Midtrans struct {
	ServerKey    string
	ClientKey    string
	IsProduction bool
}

type GCS struct {
	Type                    string
	ProjectID               string
	PrivateKeyID            string
	PrivateKey              string
	ClientEmail             string
	ClientID                string
	AuthURI                 string
	TokenURI                string
	AuthProviderX509CertURL string
	ClientX509CertURL       string
	UniverseDomain          string
	BucketName              string
}

func Init() {
	if err := LoadConfig(); err != nil {
		panic(err)
	}
}

func LoadConfig() error {
	_ = godotenv.Load()

	Config.Port = getEnvAsInt("PORT", 8080)
	Config.AppName = getEnv("APP_NAME", "soccer-booking-backend")
	Config.AppEnv = getEnv("APP_ENV", "local")
	Config.SignatureKey = getEnv("SIGNATURE_KEY", "")
	Config.Timezone = getEnv("TIMEZONE", "Asia/Jakarta")

	// Database
	Config.Database.Host = getEnv("DB_HOST", "localhost")
	Config.Database.Port = getEnvAsInt("DB_PORT", 5432)
	Config.Database.Name = getEnv("DB_NAME", "")
	Config.Database.Username = getEnv("DB_USERNAME", "")
	Config.Database.Password = getEnv("DB_PASSWORD", "")
	Config.Database.SSLMode = getEnv("DB_SSLMODE", "disable")
	Config.Database.MaxOpenConnection = getEnvAsInt("DB_MAX_OPEN_CONNS", 10)
	Config.Database.MaxLifetimeConnection = getEnvAsInt("DB_MAX_LIFETIME_CONNS", 10)
	Config.Database.MaxIdleConnection = getEnvAsInt("DB_MAX_IDLE_CONNS", 10)
	Config.Database.MaxIdleTime = getEnvAsInt("DB_MAX_IDLE_TIME", 10)

	// Redis
	Config.Redis.Host = getEnv("REDIS_HOST", "localhost")
	Config.Redis.Port = getEnvAsInt("REDIS_PORT", 6379)
	Config.Redis.Password = getEnv("REDIS_PASSWORD", "")
	Config.Redis.DB = getEnvAsInt("REDIS_DB", 0)
	Config.Redis.KeyPrefix = getEnv("REDIS_KEY_PREFIX", "soccer-booking:jwt:")

	// Rate Limiter
	Config.RateLimiterMaxRequest = getEnvAsFloat("RATE_LIMITER_MAX_REQUEST", 1000)
	Config.RateLimiterTimeSecond = getEnvAsFloat("RATE_LIMITER_TIME_SECOND", 60)

	// JWT
	Config.JwtSecretKey = getEnv("JWT_SECRET_KEY", "")
	Config.JwtExpirationTime = getEnvAsInt("JWT_EXPIRATION_TIME", 1440)

	// Kafka
	brokersStr := getEnv("KAFKA_BROKERS", "localhost:9092")
	Config.Kafka.Brokers = strings.Split(brokersStr, ",")
	Config.Kafka.TimeoutInMs = getEnvAsInt("KAFKA_TIMEOUT_IN_MS", 100)
	Config.Kafka.MaxRetry = getEnvAsInt("KAFKA_MAX_RETRY", 3)
	Config.Kafka.MaxWaitTimeInMs = getEnvAsInt("KAFKA_MAX_WAIT_TIME_IN_MS", 100)
	Config.Kafka.MaxProcessingTimeInMs = getEnvAsInt("KAFKA_MAX_PROCESSING_TIME_IN_MS", 200)
	Config.Kafka.BackoffTimeInMs = getEnvAsInt("KAFKA_BACKOFF_TIME_IN_MS", 100)
	Config.Kafka.GroupID = getEnv("KAFKA_GROUP_ID", "soccer-booking-group")
	Config.Kafka.TopicOrderCreated = getEnv("KAFKA_TOPIC_ORDER_CREATED", "order-service-created")
	Config.Kafka.TopicPaymentCallback = getEnv("KAFKA_TOPIC_PAYMENT_CALLBACK", "payment-service-callback")
	Config.Kafka.Topic = Config.Kafka.TopicPaymentCallback
	kafkaTopics := getEnv("KAFKA_TOPICS", Config.Kafka.TopicPaymentCallback)
	Config.Kafka.Topics = splitAndTrim(kafkaTopics)

	// Midtrans
	Config.Midtrans.ServerKey = getEnv("MIDTRANS_SERVER_KEY", "")
	Config.Midtrans.ClientKey = getEnv("MIDTRANS_CLIENT_KEY", "")
	Config.Midtrans.IsProduction = getEnvAsBool("MIDTRANS_IS_PRODUCTION", false)

	// GCS
	Config.GCS.Type = getEnv("GCS_TYPE", "")
	Config.GCS.ProjectID = getEnv("GCS_PROJECT_ID", "")
	Config.GCS.PrivateKeyID = getEnv("GCS_PRIVATE_KEY_ID", "")
	Config.GCS.PrivateKey = getEnv("GCS_PRIVATE_KEY", "")
	Config.GCS.ClientEmail = getEnv("GCS_CLIENT_EMAIL", "")
	Config.GCS.ClientID = getEnv("GCS_CLIENT_ID", "")
	Config.GCS.AuthURI = getEnv("GCS_AUTH_URI", "")
	Config.GCS.TokenURI = getEnv("GCS_TOKEN_URI", "")
	Config.GCS.AuthProviderX509CertURL = getEnv("GCS_AUTH_PROVIDER_X509_CERT_URL", "")
	Config.GCS.ClientX509CertURL = getEnv("GCS_CLIENT_X509_CERT_URL", "")
	Config.GCS.UniverseDomain = getEnv("GCS_UNIVERSE_DOMAIN", "")
	Config.GCS.BucketName = getEnv("GCS_BUCKET_NAME", "")

	// Allowed Origins
	allowedOriginsStr := getEnv("ALLOWED_ORIGINS", "")
	if allowedOriginsStr != "" {
		Config.AllowedOrigins = strings.Split(allowedOriginsStr, ",")
	}

	// Validation
	if Config.SignatureKey == "" {
		return errors.New("config: SIGNATURE_KEY environment variable is required")
	}
	if Config.Database.Name == "" {
		return errors.New("config: DB_NAME environment variable is required")
	}
	if Config.Database.Username == "" {
		return errors.New("config: DB_USERNAME environment variable is required")
	}
	if Config.JwtSecretKey == "" {
		return errors.New("config: JWT_SECRET_KEY environment variable is required")
	}

	return nil
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

func splitAndTrim(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsFloat(key string, defaultVal float64) float64 {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseFloat(valStr, 64); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseBool(valStr); err == nil {
		return val
	}
	return defaultVal
}
