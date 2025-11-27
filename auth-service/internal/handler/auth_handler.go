package handler

import (
	"encoding/json"
	"net/http"

	"github.com/92lucky/auth-service/internal/apperrors"
	"github.com/92lucky/auth-service/internal/model"
	"github.com/92lucky/auth-service/internal/service"
)

type AuthHandler struct {
	Service *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{
		Service: svc,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {

		var creds model.Credentials

	// Decode body
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		apperrors.WriteError(w,apperrors.New(
			"auth.register.decode",
			apperrors.KindValidation,
			http.StatusBadRequest,
			err,
			"invalid input",
		))
		return
	}

	ctx:= r.Context()
	// Register user via service
	if err := h.Service.Register(ctx, creds.Name, creds.Password); err != nil {
	
		apperrors.WriteError(w,err)
		return
	}

	// Success
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "registered",
	})
}





func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var creds model.Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		apperrors.WriteError(w, apperrors.New(
			"auth.login.decode",
			apperrors.KindValidation,
			http.StatusBadRequest,
			err,
			"invaiid input",
		))
		return
	}
 ctx := r.Context()

	token, err := h.Service.Login(ctx,creds.Name, creds.Password)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
