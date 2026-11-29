package postgrestest

import (
	"fmt"
	"log/slog"
	"strconv"

	"gorm.io/gorm"

	libgateway "github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway"
)

const (
	defaultHost     = "127.0.0.1"
	defaultPort     = "5433"
	defaultUsername = "username"
	defaultPassword = "password"
	defaultDatabase = "test"
	debugLogLevel   = "DEBUG"
)

// Config is the connection setting for the test Postgres.
type Config struct {
	Postgres libgateway.PostgresConfig
	LogLevel slog.Level
}

// ConfigFromEnv builds Config from the TEST_POSTGRES_* and TEST_LOG_LEVEL variables read by getenv.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	valueOr := func(key string, defaultValue string) string {
		if value := getenv(key); value != "" {
			return value
		}
		return defaultValue
	}

	portStr := valueOr("TEST_POSTGRES_PORT", defaultPort)
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return Config{}, fmt.Errorf("parse TEST_POSTGRES_PORT: %w", err)
	}

	logLevel := slog.LevelInfo
	if getenv("TEST_LOG_LEVEL") == debugLogLevel {
		logLevel = slog.LevelDebug
	}

	return Config{
		Postgres: libgateway.PostgresConfig{
			Username: valueOr("TEST_POSTGRES_USERNAME", defaultUsername),
			Password: valueOr("TEST_POSTGRES_PASSWORD", defaultPassword),
			Host:     valueOr("TEST_POSTGRES_HOST", defaultHost),
			Port:     port,
			Database: valueOr("TEST_POSTGRES_DATABASE", defaultDatabase),
			SSLMode:  "disable",
			Params:   nil,
		},
		LogLevel: logLevel,
	}, nil
}

// Open connects to the test Postgres described by cfg.
func Open(cfg Config, appName string) (*gorm.DB, error) {
	db, err := libgateway.OpenPostgres(&cfg.Postgres, cfg.LogLevel, appName)
	if err != nil {
		return nil, fmt.Errorf("open test postgres %s:%d: %w", cfg.Postgres.Host, cfg.Postgres.Port, err)
	}
	return db, nil
}
