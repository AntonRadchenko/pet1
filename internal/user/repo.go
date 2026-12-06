package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
	"github.com/AntonRadchenko/WebPet1/internal/tx"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

//go:generate mockery --config ../../.mockery.yml
type Repository interface {
	Create(ctx context.Context, user *userRow) (*userRow, error)
	GetAll(ctx context.Context) ([]userRow, error)
	GetByID(ctx context.Context, id uint) (userRow, error)
	Update(ctx context.Context, user *userRow) (*userRow, error)
	Delete(ctx context.Context, user *userRow) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) Create(ctx context.Context, user *userRow) (*userRow, error) {
	err := r.db.WithContext(ctx).Create(user).Error
	if err != nil {
		var pgErr *pgconn.PgError
		// првоеряем ошибку бд на дупликат бд
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperr.ErrEmailAlreadyExists
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (r *GormRepository) GetAll(ctx context.Context) ([]userRow, error) {
	var users []userRow

	err := r.db.WithContext(ctx).Find(&users).Error
	if err != nil {
		return nil, fmt.Errorf("get all users: %w", err)
	}
	return users, nil
}

func (r *GormRepository) GetByID(ctx context.Context, id uint) (userRow, error) {
	var user userRow

	err := tx.FromContext(ctx, r.db).WithContext(ctx).First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return userRow{}, apperr.ErrUserNotFound
		}
		return user, fmt.Errorf("get user by id %d: %w", id, err)
	}
	return user, nil
}

func (r *GormRepository) Update(ctx context.Context, user *userRow) (*userRow, error) {
	user.UpdatedAt = time.Now()
	err := r.db.WithContext(ctx).Save(&user).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperr.ErrEmailAlreadyExists
		}
		return nil, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}

func (r *GormRepository) Delete(ctx context.Context, user *userRow) error {
	err := tx.FromContext(ctx, r.db).WithContext(ctx).Delete(user).Error
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}
