package task

import (
	"context"
	"errors"
	"testing"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func checkErr(t *testing.T, err error, is error, field string) {
	t.Helper()
	if is != nil {
		assert.ErrorIs(t, err, is)
	}
	if field != "" {
		var ve *apperr.ValidationError
		if assert.ErrorAs(t, err, &ve) {
			assert.Equal(t, field, ve.Field)
		}
	}
}

type fakeUsers struct{ mock.Mock }

func (f *fakeUsers) EnsureExists(ctx context.Context, id uint) error {
	return f.Called(ctx, id).Error(0)
}

type fakeTx struct{}

func (fakeTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func TestCreateTask(t *testing.T) {
	// вспомогательные функции
	boolPtr := func(b bool) *bool { return &b }
	ctx := context.Background()

	// создаем слайс структур, в каждой из которых описан тестовый случай
	tests := []struct {
		name      string                                                   // имя теста
		params    CreateParams                                             // входные данные
		want      *Task                                                    // ошидаемая бизнес-модель
		mockSetup func(m *MockRepository, params CreateParams, want *Task) // функция настройки мок-репы
		wantErr   bool                                                     // флаг который говорит ожидать ли ошибку
		wantErrIs error                                                    // ожидаемая sentinel-ошибка
		wantField string                                                   // поле ValidationError
	}{
		{
			name: "успешное создание задачи",
			params: CreateParams{
				Task:   "Test",
				IsDone: boolPtr(false),
				UserID: 1,
			},
			want: &Task{
				Task:   "Test",
				IsDone: boolPtr(false),
				UserID: 1,
			},
			mockSetup: func(m *MockRepository, params CreateParams, _ *Task) {
				// Конвертируем params в taskRow для мока
				dbTask := &taskRow{
					Task:   params.Task,
					IsDone: *params.IsDone,
					UserID: params.UserID,
				}
				m.On("CountByUserID", mock.Anything, params.UserID).Return(int64(0), nil)
				m.On("Create", mock.Anything, dbTask).Return(dbTask, nil)
			},
			wantErr: false,
		},
		{
			name: "ошибка при создании в БД",
			params: CreateParams{
				Task:   "Bad task",
				IsDone: boolPtr(false),
				UserID: 1,
			},
			want:    nil,
			wantErr: true,
			mockSetup: func(m *MockRepository, params CreateParams, _ *Task) {
				dbTask := &taskRow{
					Task:   params.Task,
					IsDone: *params.IsDone,
					UserID: params.UserID,
				}
				m.On("CountByUserID", mock.Anything, params.UserID).Return(int64(0), nil)
				m.On("Create", mock.Anything, dbTask).Return(&taskRow{}, errors.New("db error"))
			},
		},
		{
			name:      "пустой task",
			params:    CreateParams{Task: "", UserID: 1},
			mockSetup: func(*MockRepository, CreateParams, *Task) {},
			wantErr:   true,
			wantField: "task",
		},
		{
			name:      "нет user_id",
			params:    CreateParams{Task: "x", UserID: 0},
			mockSetup: func(*MockRepository, CreateParams, *Task) {},
			wantErr:   true,
			wantField: "user_id",
		},
		{
			name: "лимит достигнут",
			params: CreateParams{
				Task:   "test",
				IsDone: boolPtr(false),
				UserID: 1,
			},
			want: nil,
			mockSetup: func(m *MockRepository, params CreateParams, _ *Task) {
				m.On("CountByUserID", mock.Anything, params.UserID).Return(int64(20), nil)
			},
			wantErr:   true,
			wantErrIs: apperr.ErrTaskLimitReached,
		},
		{
			name: "ошибка подсчета",
			params: CreateParams{
				Task:   "test",
				IsDone: boolPtr(false),
				UserID: 1,
			},
			want: nil,
			mockSetup: func(m *MockRepository, params CreateParams, _ *Task) {
				m.On("CountByUserID", mock.Anything, params.UserID).Return(int64(0), errors.New("db_error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests { // проходимся по тестам
		t.Run(tt.name, func(t *testing.T) { // запускаем каждый тест
			mockRepo := new(MockRepository)            // создаем для каждого теста мок-репозиоторий
			tt.mockSetup(mockRepo, tt.params, tt.want) // настройка мока

			service := NewService(mockRepo, new(fakeUsers), fakeTx{})
			result, err := service.CreateTask(ctx, tt.params)

			if tt.wantErr { // если ожидается ошибка, то проверяется что ошибка произошла
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
				assert.Nil(t, result)
			} else { // а если ошибки НЕ ожидается, то проверяется что ее нет, и что результат соответствует ожидаемому входному значению
				assert.NoError(t, err)
				assert.Equal(t, tt.want.Task, result.Task)
				assert.NotNil(t, result.IsDone)
				assert.Equal(t, *tt.want.IsDone, *result.IsDone)
				assert.Equal(t, tt.want.UserID, result.UserID)
			}

			mockRepo.AssertExpectations(t) // проверяем что все ожидаемые вызовы методов мока были выполнены
		})
	}
}

func TestGetTasks(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		mockSetup func(m *MockRepository)
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
		want      []Task
	}{
		{
			name: "успешное получение всех задач",
			mockSetup: func(m *MockRepository) {
				m.On("GetAll", mock.Anything).Return([]taskRow{
					{Task: "Task 1", IsDone: true, UserID: 1},
					{Task: "Task 2", IsDone: false, UserID: 2},
				}, nil)
			},
			wantErr: false,
			want: []Task{
				{Task: "Task 1", IsDone: &[]bool{true}[0], UserID: 1},
				{Task: "Task 2", IsDone: &[]bool{false}[0], UserID: 2},
			},
		},
		{
			name: "ошибка при получении задач",
			mockSetup: func(m *MockRepository) {
				m.On("GetAll", mock.Anything).Return(nil, errors.New("db error"))
			},
			wantErr: true,
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.mockSetup(mockRepo)

			service := NewService(mockRepo, new(fakeUsers), fakeTx{})
			result, err := service.GetTasks(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
			} else {
				assert.NoError(t, err)

				// Сравниваем длину слайсов, чтобы убедиться что они одинаковые
				assert.Equal(t, len(tt.want), len(result))

				// Если слайсы не пустые, то проходим по ним и сравниваем только важные поля
				for i := range result {
					assert.Equal(t, tt.want[i].Task, result[i].Task)
					assert.Equal(t, *tt.want[i].IsDone, *result[i].IsDone)
					assert.Equal(t, tt.want[i].UserID, result[i].UserID)
				}
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetTasksForUser(t *testing.T) {
	ctx := context.Background()

	t.Run("успешно", func(t *testing.T) {
		m := new(MockRepository)
		users := new(fakeUsers)
		users.On("EnsureExists", mock.Anything, uint(1)).Return(nil)
		m.On("GetAllForUser", mock.Anything, uint(1)).Return([]taskRow{
			{ID: 1, Task: "Task 1", UserID: 1},
		}, nil)

		result, err := NewService(m, users, fakeTx{}).GetTasksForUser(ctx, 1)

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, "Task 1", result[0].Task)
		m.AssertExpectations(t)
		users.AssertExpectations(t)
	})

	t.Run("пользователь не найден", func(t *testing.T) {
		m := new(MockRepository)
		users := new(fakeUsers)
		users.On("EnsureExists", mock.Anything, uint(999)).Return(apperr.ErrUserNotFound)

		result, err := NewService(m, users, fakeTx{}).GetTasksForUser(ctx, 999)

		assert.ErrorIs(t, err, apperr.ErrUserNotFound)
		assert.Nil(t, result)
		m.AssertExpectations(t)
		users.AssertExpectations(t)
	})
}

func TestUpdateTask(t *testing.T) {
	// Вспомогательные функции
	boolPtr := func(b bool) *bool { return &b }
	stringPtr := func(s string) *string { return &s }
	uintPtr := func(u uint) *uint { return &u }

	ctx := context.Background()

	tests := []struct {
		name      string
		id        uint
		params    UpdateParams
		want      *Task
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
		mockSetup func(m *MockRepository, id uint, params UpdateParams, want *Task)
	}{
		{
			name: "успешное обновление задачи",
			id:   1,
			params: UpdateParams{
				Task:   stringPtr("Updated task"),
				IsDone: boolPtr(true),
				UserID: uintPtr(2),
			},
			want: &Task{
				ID:     1,
				Task:   "Updated task",
				IsDone: boolPtr(true),
				UserID: 2,
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, params UpdateParams, _ *Task) {
				// 1. Существующая задача в БД (для GetByID)
				existingTask := taskRow{
					ID:     id,
					Task:   "Old task",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)

				// 2. Обновлённая задача (для Update)
				updatedTask := &taskRow{
					ID:     id,
					Task:   *params.Task,
					IsDone: *params.IsDone,
					UserID: *params.UserID,
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedTask, nil)
			},
		},
		{
			name: "обновление только текста",
			id:   2,
			params: UpdateParams{
				Task: stringPtr("New text"),
			},
			want: &Task{
				ID:     2,
				Task:   "New text",
				IsDone: boolPtr(false), // старое значение
				UserID: 1,              // старое значение
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, params UpdateParams, _ *Task) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Old task",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)

				updatedTask := &taskRow{
					ID:     id,
					Task:   *params.Task,
					IsDone: false, // не меняли
					UserID: 1,     // не меняли
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedTask, nil)
			},
		},

		{
			name: "обновление только статуса",
			id:   6,
			params: UpdateParams{
				IsDone: boolPtr(true),
				// Task и UserID - nil
			},
			want: &Task{
				ID:     6,
				Task:   "Existing task", // старое значение
				IsDone: boolPtr(true),
				UserID: 1, // старое значение
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *Task) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Existing task",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)

				updatedTask := &taskRow{
					ID:     id,
					Task:   "Existing task", // не меняли
					IsDone: true,            // обновили
					UserID: 1,               // не меняли
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedTask, nil)
			},
		},
		{
			name: "обновление только UserID",
			id:   7,
			params: UpdateParams{
				UserID: uintPtr(3),
			},
			want: &Task{
				ID:     7,
				Task:   "Existing task",
				IsDone: boolPtr(false),
				UserID: 3,
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *Task) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Existing task",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)

				updatedTask := &taskRow{
					ID:     id,
					Task:   "Existing task",
					IsDone: false,
					UserID: 3,
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedTask, nil)
			},
		},
		{
			name: "ошибка - задача не найдена",
			id:   999,
			params: UpdateParams{
				Task: stringPtr("Some task"),
			},
			want:      nil,
			wantErr:   true,
			wantErrIs: apperr.ErrTaskNotFound,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *Task) {
				m.On("GetByID", mock.Anything, id).Return(taskRow{}, apperr.ErrTaskNotFound)
			},
		},

		{
			name: "ошибка - пустая задача",
			id:   3,
			params: UpdateParams{
				Task: stringPtr(""), // пустая строка
			},
			want:      nil,
			wantErr:   true,
			wantField: "task",
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *Task) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Old task",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)
			},
		},

		{
			name:      "все поля nil - нет полей для обновления",
			id:        4,
			params:    UpdateParams{}, // все поля nil
			want:      nil,
			wantErr:   true,
			wantField: "body",
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *Task) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Existing task",
					IsDone: true,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)
			},
		},

		{
			name: "ошибка при обновлении в БД",
			id:   5,
			params: UpdateParams{
				Task:   stringPtr("Updated task"),
				IsDone: boolPtr(true),
			},
			want:    nil,
			wantErr: true,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *Task) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Old task",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)
				m.On("Update", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.mockSetup(mockRepo, tt.id, tt.params, tt.want)

			service := NewService(mockRepo, new(fakeUsers), fakeTx{})
			result, err := service.UpdateTask(ctx, tt.id, tt.params)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.want.Task, result.Task)
				assert.Equal(t, *tt.want.IsDone, *result.IsDone)
				assert.Equal(t, tt.want.UserID, result.UserID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDeleteTask(t *testing.T) {
	ctx := context.Background()

	tasks := []struct {
		name      string
		id        uint
		mockSetup func(m *MockRepository, id uint)
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
	}{
		{
			name: "успешное удаление задачи",
			id:   1,
			mockSetup: func(m *MockRepository, id uint) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Task 1",
					IsDone: false,
					UserID: 1,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)
				m.On("Delete", mock.Anything, &existingTask).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "задача не найдена",
			id:   999,
			mockSetup: func(m *MockRepository, id uint) {
				// GetByID сразу вернет ошибку так как не найдет id
				m.On("GetByID", mock.Anything, id).Return(taskRow{}, apperr.ErrTaskNotFound)
			},
			wantErr:   true,
			wantErrIs: apperr.ErrTaskNotFound,
		},
		{
			name: "ошибка при удалении в бд",
			id:   2,
			mockSetup: func(m *MockRepository, id uint) {
				existingTask := taskRow{
					ID:     id,
					Task:   "Task 2",
					IsDone: false,
					UserID: 2,
				}
				m.On("GetByID", mock.Anything, id).Return(existingTask, nil)
				// ошибка возникает при удалении из бд
				m.On("Delete", mock.Anything, &existingTask).Return(errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tasks {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.mockSetup(mockRepo, tt.id)

			service := NewService(mockRepo, new(fakeUsers), fakeTx{})
			err := service.DeleteTask(ctx, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
