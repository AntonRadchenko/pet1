package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
	"github.com/AntonRadchenko/WebPet1/internal/tx"
	"golang.org/x/crypto/bcrypt"
)

// структура параметров метода CreateUser
type CreateParams struct {
	Email    string
	Password string
}

// структура параметров метода UpdateUser
type UpdateParams struct {
	Email    *string // nil если не обновлять
	Password *string // nil если не обновлять
}

// бизнес-модель, которую возвращает сервис
type User struct {
	ID    uint
	Email string
}

type TaskRemover interface {
	DeleteByUserID(ctx context.Context, userID uint) error
}

type Service struct {
	repo    Repository
	tasks   TaskRemover
	txm     tx.Manager
	timeout time.Duration
	hasher  PasswordHasher
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type BcryptHasher struct {
	cost int
}

type Option func(*Service)

func WithTimeout(t time.Duration) Option {
	return func(s *Service) { s.timeout = t }
}

func WithHasher(p PasswordHasher) Option {
	return func(s *Service) { s.hasher = p }
}

func (b *BcryptHasher) Hash(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), b.cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hashed), nil
}

func (b *BcryptHasher) Compare(hash, password string) error {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)
	if err != nil {
		return fmt.Errorf("compare password: %w", err)
	}
	return nil
}

func NewBcryptHasher(c int) *BcryptHasher {
	return &BcryptHasher{cost: c}
}

func NewService(r Repository, tt TaskRemover, txm tx.Manager, opts ...Option) *Service {
	s := &Service{
		repo:    r,
		tasks:   tt,
		txm:     txm,
		timeout: 5 * time.Second,
		hasher:  NewBcryptHasher(bcrypt.DefaultCost),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Service) CreateUser(ctx context.Context, params CreateParams) (*User, error) {
	if strings.TrimSpace(params.Email) == "" {
		return nil, &apperr.ValidationError{Field: "email", Msg: "must not be empty"}
	}

	if strings.TrimSpace(params.Password) == "" {
		return nil, &apperr.ValidationError{Field: "password", Msg: "must not be empty"}
	}

	// хешируем пароль
	hashedPassword, err := s.hasher.Hash(params.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// создаем бд-модель (приватная)
	dbUser := &userRow{
		Email:    params.Email,
		Password: hashedPassword, // передаю в модель бд захешировнный пароль
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	createdUser, err := s.repo.Create(ctx, dbUser)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	// маппим бд-модель в бизнес-модель
	result := toUser(*createdUser)
	return &result, nil
}

func (s *Service) GetUser(ctx context.Context, id uint) (*User, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	dbUser, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id %d: %w", id, err)
	}
	result := toUser(dbUser)
	return &result, nil
}

func (s *Service) GetUsers(ctx context.Context) ([]User, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	dbUsers, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}

	// маппим бд-модель в бизнес-модель
	return toUsers(dbUsers), nil
}

func (s *Service) EnsureExists(ctx context.Context, id uint) error {
	_, err := s.GetUser(ctx, id)
	return err
}

func (s *Service) UpdateUser(ctx context.Context, id uint, params UpdateParams) (*User, error) {
	getCtx, getCancel := context.WithTimeout(ctx, s.timeout)
	defer getCancel()

	dbUser, err := s.repo.GetByID(getCtx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id %d: %w", id, err)
	}

	updated := false

	if params.Email != nil {
		if strings.TrimSpace(*params.Email) == "" {
			return nil, &apperr.ValidationError{Field: "email", Msg: "must not be empty"}
		}
		dbUser.Email = *params.Email
		updated = true
	}

	if params.Password != nil {
		if strings.TrimSpace(*params.Password) == "" {
			return nil, &apperr.ValidationError{Field: "password", Msg: "must not be empty"}
		}
		// хешируем пароль с реквеста
		hashed, err := s.hasher.Hash(*params.Password)
		if err != nil {
			return nil, fmt.Errorf("hash password for user %d: %w", id, err)
		}
		dbUser.Password = hashed
		updated = true
	}

	if !updated {
		return nil, apperr.NoFieldsToUpdate()
	}

	updCtx, updCancel := context.WithTimeout(ctx, s.timeout)
	defer updCancel()

	updatedUser, err := s.repo.Update(updCtx, &dbUser)
	if err != nil {
		return nil, fmt.Errorf("update user by id %d: %w", id, err)
	}

	// маппим бд-модель в бизнес-модель
	result := toUser(*updatedUser)
	return &result, nil
}

func (s *Service) DeleteUser(ctx context.Context, id uint) error {
	err := s.txm.Do(ctx, func(ctx context.Context) error {
		getCtx, getCancel := context.WithTimeout(ctx, s.timeout)
		defer getCancel()

		user, err := s.repo.GetByID(getCtx, id)
		if err != nil {
			return fmt.Errorf("get user by id %d: %w", id, err)
		}

		delCtx, delCancel := context.WithTimeout(ctx, s.timeout)
		defer delCancel()

		if err := s.tasks.DeleteByUserID(delCtx, user.ID); err != nil {
			return fmt.Errorf("delete tasks of user %d: %w", user.ID, err)
		}

		if err := s.repo.Delete(delCtx, &user); err != nil {
			return fmt.Errorf("delete user by id %d: %w", id, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}
