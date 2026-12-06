package user

import (
	"context"
	"errors"
	"testing"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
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

// заглушка вместо репо задач (реализует TaskRemover)
type fakeTasks struct {
	mock.Mock
}

func (f *fakeTasks) DeleteByUserID(ctx context.Context, userID uint) error {
	args := f.Called(ctx, userID)
	return args.Error(0)
}

type fakeTx struct{}

func (fakeTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func TestCreateUser(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		params    CreateParams
		want      *User
		mockSetup func(m *MockRepository, params CreateParams, want *User)
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
	}{
		{
			name: "успешное создание пользователя",
			params: CreateParams{
				Email:    "test@example.com",
				Password: "123",
			},
			want: &User{
				Email: "test@example.com",
			},
			mockSetup: func(m *MockRepository, params CreateParams, _ *User) {
				dbUser := &userRow{
					ID:       41,
					Email:    params.Email,
					Password: "$2a$10$hashed123",
				}
				m.On("Create", mock.Anything, mock.Anything).Return(dbUser, nil)
			},
			wantErr: false,
		},
		{
			name: "ошибка - email пустой",
			params: CreateParams{
				Email:    "",
				Password: "password123",
			},
			want: nil,
			mockSetup: func(_ *MockRepository, _ CreateParams, _ *User) {
				// Мок не вызывается
			},
			wantErr:   true,
			wantField: "email",
		},
		{
			name: "ошибка - пароль пустой",
			params: CreateParams{
				Email:    "test@example.com",
				Password: "",
			},
			want: nil,
			mockSetup: func(_ *MockRepository, _ CreateParams, _ *User) {
				// Мок не вызывается
			},
			wantErr:   true,
			wantField: "password",
		},
		{
			name: "ошибка при создании в БД",
			params: CreateParams{
				Email:    "test@example.com",
				Password: "password123",
			},
			want:    nil,
			wantErr: true,
			mockSetup: func(m *MockRepository, _ CreateParams, _ *User) {
				m.On("Create", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))
			},
		},
		{
			name:   "ошибка - email уже существует",
			params: CreateParams{Email: "test@example.com", Password: "password123"},
			want:   nil,
			mockSetup: func(m *MockRepository, _ CreateParams, _ *User) {
				m.On("Create", mock.Anything, mock.Anything).Return(nil, apperr.ErrEmailAlreadyExists)
			},
			wantErr:   true,
			wantErrIs: apperr.ErrEmailAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.mockSetup(mockRepo, tt.params, tt.want)

			service := NewService(mockRepo, new(fakeTasks), fakeTx{}, WithHasher(NewBcryptHasher(bcrypt.MinCost)))
			result, err := service.CreateUser(ctx, tt.params)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotZero(t, result.ID) // ID > 0
				assert.Equal(t, tt.want.Email, result.Email)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetUser(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		id        uint
		want      *User
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
		mockSetup func(m *MockRepository, id uint)
	}{
		{
			name: "успешное получение пользователя",
			id:   1,
			want: &User{
				ID:    1,
				Email: "test@example.com",
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint) {
				m.On("GetByID", mock.Anything, id).Return(userRow{
					ID:    1,
					Email: "test@example.com",
				}, nil)
			},
		},
		{
			name:      "ошибка при обращении к репозиторию",
			id:        999,
			want:      nil,
			wantErr:   true,
			wantErrIs: apperr.ErrUserNotFound,
			mockSetup: func(m *MockRepository, id uint) {
				m.On("GetByID", mock.Anything, id).Return(userRow{}, apperr.ErrUserNotFound)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.mockSetup(mockRepo, tt.id)

			service := NewService(mockRepo, new(fakeTasks), fakeTx{})
			result, err := service.GetUser(ctx, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.ID, result.ID)
				assert.Equal(t, tt.want.Email, result.Email)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetUsers(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		mockSetup func(m *MockRepository)
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
		want      []User
	}{
		{
			name: "успешное получение всех пользователей",
			mockSetup: func(m *MockRepository) {
				m.On("GetAll", mock.Anything).Return([]userRow{
					{Email: "user1@example.com"},
					{Email: "user2@example.com"},
				}, nil)
			},
			wantErr: false,
			want: []User{
				{Email: "user1@example.com"},
				{Email: "user2@example.com"},
			},
		},
		{
			name: "ошибка при получении пользователей",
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

			service := NewService(mockRepo, new(fakeTasks), fakeTx{})
			result, err := service.GetUsers(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
			} else {
				assert.NoError(t, err)

				// Сравниваем длину слайсов, чтобы убедиться что они одинаковые
				assert.Equal(t, len(tt.want), len(result))

				// Если слайсы не пустые, то проходим по ним и сравниваем только важные поля
				for i := range result {
					assert.Equal(t, tt.want[i].Email, result[i].Email)
				}
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestEnsureExists(t *testing.T) {
	ctx := context.Background()

	t.Run("пользователь есть", func(t *testing.T) {
		m := new(MockRepository)
		m.On("GetByID", mock.Anything, uint(1)).Return(userRow{ID: 1}, nil)

		err := NewService(m, new(fakeTasks), fakeTx{}).EnsureExists(ctx, 1)

		assert.NoError(t, err)
		m.AssertExpectations(t)
	})

	t.Run("пользователя нет", func(t *testing.T) {
		m := new(MockRepository)
		m.On("GetByID", mock.Anything, uint(999)).Return(userRow{}, apperr.ErrUserNotFound)

		err := NewService(m, new(fakeTasks), fakeTx{}).EnsureExists(ctx, 999)

		assert.ErrorIs(t, err, apperr.ErrUserNotFound)
		m.AssertExpectations(t)
	})
}

func TestUpdateUser(t *testing.T) {
	stringPtr := func(s string) *string { return &s }
	ctx := context.Background()

	tests := []struct {
		name      string
		id        uint
		params    UpdateParams
		want      *User
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
		mockSetup func(m *MockRepository, id uint, params UpdateParams, want *User)
	}{
		{
			name: "успешное обновление пользователя",
			id:   1,
			params: UpdateParams{
				Email:    stringPtr("newemail@example.com"),
				Password: stringPtr("newpassword123"),
			},
			want: &User{
				ID:    1,
				Email: "newemail@example.com",
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, params UpdateParams, _ *User) {
				// 1. Существующий пользователь в БД (для GetByID)
				existingUser := userRow{
					ID:       id,
					Email:    "oldemail@example.com",
					Password: "hashed_old123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)

				// 2. Обновлённый пользователь (для Update)
				updatedUser := &userRow{
					ID:       id,
					Email:    *params.Email,
					Password: "hashed_new123",
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedUser, nil)
			},
		},
		{
			name: "обновление только email",
			id:   2,
			params: UpdateParams{
				Email: stringPtr("newemail@example.com"),
			},
			want: &User{
				ID:    2,
				Email: "newemail@example.com",
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, params UpdateParams, _ *User) {
				existingUser := userRow{
					ID:       id,
					Email:    "oldemail@example.com",
					Password: "hashed123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)

				updatedUser := &userRow{
					ID:       id,
					Email:    *params.Email,
					Password: "hashed123",
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedUser, nil)
			},
		},
		{
			name: "обновление только пароля",
			id:   3,
			params: UpdateParams{
				Password: stringPtr("newpassword123"),
			},
			want: &User{
				ID:    3,
				Email: "existing@example.com", // email остается прежним
			},
			wantErr: false,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *User) {
				existingUser := userRow{
					ID:       id,
					Email:    "existing@example.com",
					Password: "hashed_old123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)

				updatedUser := &userRow{
					ID:       id,
					Email:    "existing@example.com", // email не меняется
					Password: "hashed_new123",        // новый хэш
				}
				m.On("Update", mock.Anything, mock.Anything).Return(updatedUser, nil)
			},
		},
		{
			name: "ошибка - пользователь не найден",
			id:   999,
			params: UpdateParams{
				Email: stringPtr("newemail@example.com"),
			},
			want:      nil,
			wantErr:   true,
			wantErrIs: apperr.ErrUserNotFound,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *User) {
				m.On("GetByID", mock.Anything, id).Return(userRow{}, apperr.ErrUserNotFound)
			},
		},
		{
			name: "ошибка - пустой email",
			id:   4,
			params: UpdateParams{
				Email: stringPtr(""), // пустая строка
			},
			want:      nil,
			wantErr:   true,
			wantField: "email",
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *User) {
				existingUser := userRow{
					ID:       id,
					Email:    "existing@example.com",
					Password: "hashed123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
			},
		},
		{
			name:      "все поля nil - нет полей для обновления",
			id:        5,
			params:    UpdateParams{}, // все поля nil
			want:      nil,
			wantErr:   true,
			wantField: "body",
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *User) {
				existingUser := userRow{
					ID:       id,
					Email:    "existing@example.com",
					Password: "hashed123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
			},
		},
		{
			name: "ошибка - пустой пароль",
			id:   6,
			params: UpdateParams{
				Password: stringPtr(""), // пустая строка
			},
			want:      nil,
			wantErr:   true,
			wantField: "password",
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *User) {
				existingUser := userRow{
					ID:       id,
					Email:    "existing@example.com",
					Password: "hashed123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
			},
		},
		{
			name: "ошибка при обновлении в БД",
			id:   7,
			params: UpdateParams{
				Email: stringPtr("newemail@example.com"),
			},
			want:    nil,
			wantErr: true,
			mockSetup: func(m *MockRepository, id uint, _ UpdateParams, _ *User) {
				existingUser := userRow{
					ID:       id,
					Email:    "existing@example.com",
					Password: "hashed123",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
				m.On("Update", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.mockSetup(mockRepo, tt.id, tt.params, tt.want)

			service := NewService(mockRepo, new(fakeTasks), fakeTx{}, WithHasher(NewBcryptHasher(bcrypt.MinCost)))
			result, err := service.UpdateUser(ctx, tt.id, tt.params)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.want.ID, result.ID)
				assert.Equal(t, tt.want.Email, result.Email)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		id        uint
		mockSetup func(m *MockRepository, tasks *fakeTasks, id uint)
		wantErr   bool
		wantErrIs error  // ожидаемая sentinel-ошибка
		wantField string // поле ValidationError
	}{
		{
			name: "успешное удаление пользователя",
			id:   1,
			mockSetup: func(m *MockRepository, tasks *fakeTasks, id uint) {
				existingUser := userRow{
					ID:       id,
					Email:    "user@example.com",
					Password: "hashed_password",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
				tasks.On("DeleteByUserID", mock.Anything, id).Return(nil)
				m.On("Delete", mock.Anything, &existingUser).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "пользователь не найден",
			id:   999,
			mockSetup: func(m *MockRepository, _ *fakeTasks, id uint) {
				m.On("GetByID", mock.Anything, id).Return(userRow{}, apperr.ErrUserNotFound)
			},
			wantErr:   true,
			wantErrIs: apperr.ErrUserNotFound,
		},
		{
			name: "ошибка при удалении в бд",
			id:   2,
			mockSetup: func(m *MockRepository, tasks *fakeTasks, id uint) {
				existingUser := userRow{
					ID:       id,
					Email:    "user2@example.com",
					Password: "hashed_password2",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
				tasks.On("DeleteByUserID", mock.Anything, id).Return(nil)
				m.On("Delete", mock.Anything, &existingUser).Return(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "ошибка при удалении задач пользователя",
			id:   3,
			mockSetup: func(m *MockRepository, tasks *fakeTasks, id uint) {
				existingUser := userRow{
					ID:    id,
					Email: "user3@example.com",
				}
				m.On("GetByID", mock.Anything, id).Return(existingUser, nil)
				tasks.On("DeleteByUserID", mock.Anything, id).Return(errors.New("db error"))
				// delete после ошибки не вызовется
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tasks := new(fakeTasks)
			tt.mockSetup(mockRepo, tasks, tt.id)

			service := NewService(mockRepo, tasks, fakeTx{})
			err := service.DeleteUser(ctx, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				checkErr(t, err, tt.wantErrIs, tt.wantField)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
			tasks.AssertExpectations(t)
		})
	}
}
