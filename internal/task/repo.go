package task

import (
	"context"
	"errors"
	"fmt"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
	"github.com/AntonRadchenko/WebPet1/internal/tx"
	"gorm.io/gorm"
)

// 2. repo-слой (руки)

// GormRepository — слой доступа к данным
// здесь хранятся методы, которые напрямую обращаются к бд
// этот слой ничего не думает, не валидирует — просто делает CRUD-запросы

// интерфейс для репозитория задач Repository (служит связующим звеном между двумя структурами:
// реальной структурой GormRepository и мок-структурой MockRepository);
// То есть Repository описывает контракт,
// который должен быть реализован любым объектом, претендующим на роль репозитория

//go:generate mockery --config ../../.mockery.yml
type Repository interface {
	CountByUserID(ctx context.Context, userID uint) (int64, error)
	Create(ctx context.Context, task *taskRow) (*taskRow, error)
	GetAll(ctx context.Context) ([]taskRow, error)
	GetByID(ctx context.Context, id uint) (taskRow, error)
	GetAllForUser(ctx context.Context, userID uint) ([]taskRow, error)
	Update(ctx context.Context, task *taskRow) (*taskRow, error)
	Delete(ctx context.Context, task *taskRow) error
	DeleteByUserID(ctx context.Context, userID uint) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CountByUserID(ctx context.Context, userID uint) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&taskRow{}).Where("user_id = ?", userID).Count(&n).Error
	if err != nil {
		return 0, fmt.Errorf("count tasks by user %d: %w", userID, err)
	}
	return n, nil
}

// Create - добавляет новую задачу в таблицу
func (r *GormRepository) Create(ctx context.Context, task *taskRow) (*taskRow, error) {
	err := r.db.WithContext(ctx).Create(task).Error // передаем указатель в ORM
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return task, nil // передаем объект задачи обратно в сервис
}

// GetAll - возвращает все задачи из таблицы
func (r *GormRepository) GetAll(ctx context.Context) ([]taskRow, error) {
	var tasks []taskRow

	err := r.db.WithContext(ctx).Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("get all tasks: %w", err)
	}
	return tasks, nil
}

// GetByID - возвращает задачу по ID
func (r *GormRepository) GetByID(ctx context.Context, id uint) (taskRow, error) {
	var task taskRow
	err := tx.FromContext(ctx, r.db).WithContext(ctx).First(&task, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// если задачи нет,
			return taskRow{}, apperr.ErrTaskNotFound
		}
		return task, fmt.Errorf("get task by id: %d: %w", id, err)
	}
	return task, nil
}

func (r *GormRepository) GetAllForUser(ctx context.Context, userID uint) ([]taskRow, error) {
	var tasks []taskRow

	err := r.db.WithContext(ctx).Where("user_id=?", userID).Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("get tasks for user %d: %w", userID, err)
	}
	return tasks, nil
}

// Update - обновляет задачу (текст задачи)
func (r *GormRepository) Update(ctx context.Context, task *taskRow) (*taskRow, error) {
	err := tx.FromContext(ctx, r.db).WithContext(ctx).Save(&task).Error
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return task, nil
}

// Delete - удаляет задачу по ID
func (r *GormRepository) Delete(ctx context.Context, task *taskRow) error {
	err := r.db.WithContext(ctx).Delete(task).Error
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}

func (r *GormRepository) DeleteByUserID(ctx context.Context, userID uint) error {
	err := tx.FromContext(ctx, r.db).WithContext(ctx).
		Where("user_id = ?", userID).Delete(&taskRow{}).Error
	if err != nil {
		return fmt.Errorf("delete tasks for user %d: %w", userID, err)
	}
	return nil
}
