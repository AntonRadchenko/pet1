package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// веб сервер
	HTTPPort string

	// бдшка
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	DBTimeout       time.Duration
	MaxTasksPerUser int
}

func Load() (Config, error) {
	_ = godotenv.Load() // читает .env и сам закидывает переменные в систему

	var cfg Config

	// обязательные
	cfg.DBHost = os.Getenv("DB_HOST")
	if cfg.DBHost == "" {
		return Config{}, fmt.Errorf("DB_HOST обязателен")
	}

	cfg.DBUser = os.Getenv("DB_USER")
	if cfg.DBUser == "" {
		return Config{}, fmt.Errorf("DB_USER обязателен")
	}

	cfg.DBPassword = os.Getenv("DB_PASSWORD")
	if cfg.DBPassword == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD обязателен")
	}

	cfg.DBName = os.Getenv("DB_NAME")
	if cfg.DBName == "" {
		return Config{}, fmt.Errorf("DB_NAME обязателен")
	}

	// необязательные
	cfg.DBPort = os.Getenv("DB_PORT")
	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}

	cfg.HTTPPort = os.Getenv("HTTP_PORT")
	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8080"
	}

	cfg.DBSSLMode = os.Getenv("DB_SSLMODE")
	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = "disable"
	}

	timeoutStr := os.Getenv("DB_TIMEOUT")
	if timeoutStr == "" {
		cfg.DBTimeout = 10 * time.Second
	} else {
		t, err := time.ParseDuration(timeoutStr)
		if err != nil {
			return Config{}, fmt.Errorf("неверный формат DB_TIMEOUT: %w", err)
		}
		cfg.DBTimeout = t
	}
	return cfg, nil
}
