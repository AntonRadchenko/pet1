package db

import (
	"context"
	"fmt"
	"time"

	"github.com/AntonRadchenko/WebPet1/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 1. db-слой (инструмент)

// этот слой отвечает только за подключение к базе данных и миграцию
// здесь нет бизнес-логики, нет работы с HTTP
// он просто открывает соединение и отдаёт объект GORM наружу

// функция для инициализации подключения и работы с бд
func New(cfg *config.Config) (*gorm.DB, error) {
	// 1) собираем dsn из полей конфига
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)

	// 2) открываем соединение с бд (по нашим данным)
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// 3) получаем объект sql.DB для настройки пула
	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 4) настраиваем пул соединений
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 5) пинг с таймаутом из конфига
	// контекст который отменится через заданное время
	ctx, cancel := context.WithTimeout(context.Background(), cfg.DBTimeout)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return gormDB, nil
}
