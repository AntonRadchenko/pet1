package task

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
	"github.com/AntonRadchenko/WebPet1/internal/tx"
)

// 3. service-слой (мозг)

// Service — слой бизнес-логики (есть ссылка на GormRepository) --
// -- то есть вызывает методы репозитория, добавляя логику (валидация, проверка данных)
// то есть решается, что делать дальше
// этот слой не знает, как работает база — он использует GormRepository для доступа к данным

// структура параметров метода CreateTask
type CreateParams struct {
	Task   string
	IsDone *bool
	UserID uint
}

// структура параметров метода UpdateTask
type UpdateParams struct {
	Task   *string
	IsDone *bool
	UserID *uint
}

type UserChecker interface {
	EnsureExists(ctx context.Context, id uint) error
}

// бизнес-модель, которую возвращает сервис
type Task struct {
	ID     uint
	Task   string
	IsDone *bool
	UserID uint
}

type Service struct {
	repo            Repository // используем интерфейс
	users           UserChecker
	txm             tx.Manager
	timeout         time.Duration
	logger          *slog.Logger
	clock           Clock
	maxTasksPerUser int
}

type Option func(*Service)

type Clock interface {
	Now() time.Time
}

type realClock struct{}

func WithTimeout(t time.Duration) Option {
	return func(s *Service) { s.timeout = t }
}

func WithLogger(l *slog.Logger) Option {
	return func(s *Service) { s.logger = l }
}

func (realClock) Now() time.Time {
	return time.Now()
}

func WithClock(c Clock) Option {
	return func(s *Service) { s.clock = c }
}

func WithMaxTasksPerUser(m int) Option {
	return func(s *Service) { s.maxTasksPerUser = m }
}

// конструктор NewService - связывает сервис и репозиторий
func NewService(r Repository, uu UserChecker, txm tx.Manager, opts ...Option) *Service {
	s := &Service{
		repo:            r,
		users:           uu,
		txm:             txm,
		timeout:         5 * time.Second,
		logger:          slog.Default(),
		clock:           realClock{},
		maxTasksPerUser: 20,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// CreateTask - создает новую задачу (с проверкой что она не пустя)
func (s *Service) CreateTask(ctx context.Context, params CreateParams) (*Task, error) {
	// проверка на пустой тип задачи
	if strings.TrimSpace(params.Task) == "" {
		return nil, &apperr.ValidationError{Field: "task", Msg: "must not be empty"}
	}

	if params.UserID == 0 {
		return nil, &apperr.ValidationError{Field: "user_id", Msg: "is required"}
	}

	// если isDone не был передан пользователем, то он будет по умолчанию false
	isDone := false
	if params.IsDone != nil { // если done не пустой, то есть был передан в бади
		isDone = *params.IsDone // то обновляем его по указателю
	}

	// создаем бд-модель
	dbTask := &taskRow{
		Task:   params.Task,
		IsDone: isDone,
		UserID: params.UserID,
	}

	cntCtx, cntCancel := context.WithTimeout(ctx, s.timeout)
	defer cntCancel()

	taskCount, err := s.repo.CountByUserID(cntCtx, params.UserID)
	if err != nil {
		s.logger.Error("count tasks failed", "user_id", params.UserID, "err", err)
		return nil, fmt.Errorf("count tasks: %w", err)
	}
	// проверяем на лимит тасок
	if taskCount >= int64(s.maxTasksPerUser) {
		s.logger.Warn("task limit reached", "user_id", params.UserID)
		return nil, apperr.ErrTaskLimitReached
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	createdTask, err := s.repo.Create(ctx, dbTask) // передаем данные в репозиторий
	if err != nil {
		s.logger.Error("create task failed", "user_id", params.UserID, "err", err)
		return nil, fmt.Errorf("create task: %w", err)
	}

	s.logger.Info("task created", "task_id", createdTask.ID, "user_id", createdTask.UserID)
	// маппим бд-модель в бизнес-модель
	result := toTask(*createdTask)
	return &result, nil
}

// GetTasks - возвращает все задачи
func (s *Service) GetTasks(ctx context.Context) ([]Task, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	dbTasks, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}

	// маппим бд-модель в бизнес-модель
	return toTasks(dbTasks), nil
}

func (s *Service) GetTasksForUser(ctx context.Context, userID uint) ([]Task, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if err := s.users.EnsureExists(ctx, userID); err != nil {
		return nil, err
	}
	dbTasks, err := s.repo.GetAllForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get tasks for user %d: %w", userID, err)
	}

	return toTasks(dbTasks), nil
}

// GetTasksWithPagination — заготовка для пагинации
func (s *Service) GetTasksWithPagination(_ int, _ int) {
	// TODO: реализовать запрос с limit и offset
}

func (s *Service) UpdateTask(ctx context.Context, id uint, params UpdateParams) (*Task, error) {
	var result *Task

	err := s.txm.Do(ctx, func(ctx context.Context) error {
		// делаем 2 одельных таймаута для двух разных методов репо (GetByID и Update)
		getCtx, getCancel := context.WithTimeout(ctx, s.timeout)
		defer getCancel()

		dbTask, err := s.repo.GetByID(getCtx, id)
		if err != nil {
			return fmt.Errorf("get task by id %d: %w", id, err)
		}

		updated := false
		if params.Task != nil {
			// проверяем что таска не nil перед ее обновлением
			if strings.TrimSpace(*params.Task) == "" {
				return &apperr.ValidationError{Field: "task", Msg: "must not be empty"}
			}
			// обновляем
			dbTask.Task = *params.Task // обновляем таску если она была передана для обновления
			updated = true
		}

		if params.IsDone != nil {
			// обновляем
			dbTask.IsDone = *params.IsDone // обновляем флаг is_done если он был передан для обновления
			updated = true
		}

		if params.UserID != nil {
			if *params.UserID == 0 {
				return &apperr.ValidationError{Field: "user_id", Msg: "must not be 0"}
			}
			dbTask.UserID = *params.UserID
			updated = true
		}

		if !updated {
			return apperr.NoFieldsToUpdate()
		}

		updCtx, updCancel := context.WithTimeout(ctx, s.timeout)
		defer updCancel()

		// обновляем задачу
		dbTask.UpdatedAt = s.clock.Now()

		updatedTask, err := s.repo.Update(updCtx, &dbTask)
		if err != nil {
			return fmt.Errorf("update task by id %d: %w", id, err)
		}

		// маппим бд-модель в бизнес-модель
		t := toTask(*updatedTask)
		result = &t
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) DeleteTask(ctx context.Context, id uint) error {
	getCtx, getCancel := context.WithTimeout(ctx, s.timeout)
	defer getCancel()

	// ищем задачу по ID
	task, err := s.repo.GetByID(getCtx, id)
	if err != nil {
		return fmt.Errorf("get task by id %d: %w", id, err)
	}

	delCtx, delCancel := context.WithTimeout(ctx, s.timeout)
	defer delCancel()

	// удаляем задачу
	err = s.repo.Delete(delCtx, &task)
	if err != nil {
		return fmt.Errorf("delete task by id %d: %w", id, err)
	}
	return nil
}
