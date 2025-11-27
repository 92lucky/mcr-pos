package apperrors

import (
	"errors"
	"net/http"
)

func StatusCode(err error) int {
	var e *AppError
	if errors.As(err, &e) {
		return e.Status
	}
	return http.StatusInternalServerError
}
