package apperrors

import (
	"errors"
	"fmt"
)

type ErrorKind string

const (
	KindValidation ErrorKind = "validation"
	KindDatabase   ErrorKind = "database"
	KindAuth       ErrorKind = "auth"
	KindNotFound   ErrorKind = "not_found"
	KindUnknown    ErrorKind = "unknown"
)

type AppError struct {
	Op      string
	Kind    ErrorKind
	Message string
	Status  int
	Err     error
}

var (
    ErrUserExist = errors.New("already exist")
    ErrNotFound  = errors.New("not found")
	ErrDuplicateUser = errors.New("duplicate user")
    ErrUserNotFound  = errors.New("user not found")
)


func (e *AppError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s failed: %s (%v)", e.Op, e.Message, e.Err)
	}
	return fmt.Sprintf("%s failed: %v", e.Op, e.Err)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(op string, kind ErrorKind, status int, err error, msg string) *AppError {
	return &AppError{
		Op:      op,
		Kind:    kind,
		Status:  status,
		Err:     err,
		Message: msg,
	}
}
