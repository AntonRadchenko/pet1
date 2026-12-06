package httperr

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/AntonRadchenko/WebPet1/internal/apperr"
)

type body struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// тут ошибка превращается в HTTP-ответ
func Handle(w http.ResponseWriter, _ *http.Request, err error) {
	var valErr *apperr.ValidationError

	switch {
	case errors.As(err, &valErr):
		write(w, http.StatusBadRequest, body{
			Code:    "validation_error",
			Message: valErr.Msg,
			Details: map[string]any{"field": valErr.Field},
		})
	case errors.Is(err, apperr.ErrUserNotFound):
		write(w, http.StatusNotFound, body{
			Code:    "user_not_found",
			Message: "user not found",
		})
	case errors.Is(err, apperr.ErrTaskNotFound):
		write(w, http.StatusNotFound, body{
			Code:    "task_not_found",
			Message: "task not found",
		})
	case errors.Is(err, apperr.ErrEmailAlreadyExists):
		write(w, http.StatusConflict, body{
			Code:    "email_already_exists",
			Message: "email already exists",
		})
	case errors.Is(err, apperr.ErrTaskLimitReached):
		write(w, http.StatusConflict, body{
			Code:    "task_limit_reached",
			Message: "task limit reached",
		})
	default:
		log.Printf("internal error: %v", err) // остальные причины в лог
		write(w, http.StatusInternalServerError, body{
			Code:    "internal_error",
			Message: "internal server error",
		})
	}
}

func write(w http.ResponseWriter, status int, b body) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(b)
}
