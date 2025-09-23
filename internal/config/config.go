package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	OpenFGA  OpenFGAConfig
	Auth     AuthConfig
	Server   ServerConfig
}

type AppConfig struct {
	Name        string
	Environment string
	Version     string
	LogLevel    string
}

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type OpenFGAConfig struct {
	StoreID string
	APIHost string
}

type AuthConfig struct {
	AutheliaURL string
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

func Load() *Config {
	return &Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "DCC"),
			Environment: getEnv("ENV", "development"),
			Version:     getEnv("APP_VERSION", "1.0.0"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{
			URL:             getEnv("DATABASE_URL", ""),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", "5m"),
			ConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", "5m"),
		},
		OpenFGA: OpenFGAConfig{
			StoreID: getEnv("OPENFGA_STORE_ID", ""),
			APIHost: getEnv("OPENFGA_API_HOST", "http://openfga:8080"),
		},
		Auth: AuthConfig{
			AutheliaURL: getEnv("AUTHELIA_URL", "http://authelia:9091"),
		},
		Server: ServerConfig{
			Port:            getEnv("PORT", "8081"),
			ReadTimeout:     getEnvDuration("SERVER_READ_TIMEOUT", "10s"),
			WriteTimeout:    getEnvDuration("SERVER_WRITE_TIMEOUT", "10s"),
			ShutdownTimeout: getEnvDuration("SERVER_SHUTDOWN_TIMEOUT", "5s"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	if duration, err := time.ParseDuration(defaultValue); err == nil {
		return duration
	}
	return time.Second * 30
}