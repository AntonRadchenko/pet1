package tx

import (
	"context"

	"gorm.io/gorm"
)

type Manager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type txKey struct{}

type GormManager struct {
	db *gorm.DB
}

func NewGormManager(db *gorm.DB) *GormManager {
	return &GormManager{db: db}
}

// выполняет fn внутри транзакции (шаги внутри транзакции)
func (t *GormManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	err := t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
	return err
}

// на этапе репозитория достает tx из контекста
func FromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if gormTx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return gormTx
	}
	return fallback
}
