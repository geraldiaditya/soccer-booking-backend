package database

import (
	"fmt"
	"net/url"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type PostgresConfig struct {
	Host                  string
	Port                  int
	Username              string
	Password              string
	Name                  string
	SSLMode               string
	AppEnv                string
	MaxOpenConnection     int
	MaxLifetimeConnection int
	MaxIdleConnection     int
	MaxIdleTime           int
}

func InitDatabase(cfg PostgresConfig) (*gorm.DB, error) {
	sslMode := cfg.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}

	encodedPassword := url.QueryEscape(cfg.Password)
	uri := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Username,
		encodedPassword,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		url.QueryEscape(sslMode),
	)

	db, err := gorm.Open(postgres.Open(uri), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel(cfg.AppEnv)),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConnection)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConnection)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.MaxLifetimeConnection) * time.Second)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.MaxIdleTime) * time.Second)
	return db, nil
}

func gormLogLevel(appEnv string) logger.LogLevel {
	switch appEnv {
	case "local", "development", "dev":
		return logger.Info
	case "test":
		return logger.Silent
	default:
		return logger.Warn
	}
}
