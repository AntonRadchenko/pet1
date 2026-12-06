package apperr

import "errors"

var (
	ErrTaskNotFound       = errors.New("task not found")
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrTaskLimitReached   = errors.New("task limit reached")
)

type ValidationError struct {
	Field string
	Msg   string
}

// необходимо, чтобы тип был ошибкой и в логах было читаемое сообщение
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Msg
}

func NoFieldsToUpdate() error {
	return &ValidationError{Field: "body", Msg: "no fields to update"}
}
