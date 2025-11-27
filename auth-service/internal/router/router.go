package router

import (
	"net/http"

	"github.com/92lucky/auth-service/internal/handler"
	"github.com/92lucky/auth-service/internal/service"
	"github.com/gorilla/mux"
)

// NewRouter membuat router utama
// Menyusun route, middleware, dan base path
func NewRouter(authHandler *handler.AuthHandler, limiter *service.RateLimiter) *mux.Router {
	r := mux.NewRouter()

	// Subrouter khusus auth (dengan rate limit)
	authRouter := r.PathPrefix("/api/v1").Subrouter()
	authRouter.Use(limiter.Middleware) // pasang rate limiter hanya untuk route auth

	// Route register & login
	authRouter.HandleFunc("/register", authHandler.Register).Methods("POST")
	authRouter.HandleFunc("/login", authHandler.Login).Methods("POST")

	// Contoh route tanpa rate limit (health check)
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	return r
}
