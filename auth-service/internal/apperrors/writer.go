package apperrors

import (
	"errors"
	"net/http"
)

func WriteError(w http.ResponseWriter, err error) {
	code := StatusCode(err)

	var e *AppError
	if errors.As(err, &e) && e.Message !="" {
		http.Error(w, e.Message, code)
		return
	}

	http.Error(w, "internal server error", http.StatusInternalServerError)
}
