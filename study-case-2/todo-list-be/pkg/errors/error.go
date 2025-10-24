package errors

import (
	"errors"
	"net/http"
)

var (
	ErrDuplicate             = errors.New("duplicate")
	ErrInvalidPassword       = errors.New("invalid password")
	ErrUserNotFound          = errors.New("user not found")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrIdentityAlreadyExists = errors.New("identity already exists")
	ErrInternalServerError   = errors.New("internal server error")
	ErrTaskNotFound          = errors.New("task not found")
	ErrSubTaskNotFound       = errors.New("subtask not found")
)

func ErrorResPonse(err error) (int, error) {
	switch err {
	case ErrInvalidPassword:
		return http.StatusBadRequest, err
	case ErrUserNotFound,
		ErrTaskNotFound,
		ErrSubTaskNotFound:
		return http.StatusNotFound, err
	case ErrIdentityAlreadyExists:
		return http.StatusConflict, err
	default:
		return http.StatusInternalServerError, ErrInternalServerError
	}
}
