package routes

import (
	"github.com/92lucky/product-service/internal/handler"
	"github.com/gorilla/mux"
)

func RegisterProductRoutes(r *mux.Router, h *handler.ProductHandler) {
	r.HandleFunc("/products", h.GetAll).Methods("GET")
	r.HandleFunc("/products/{id}", h.GetByID).Methods("GET")
	r.HandleFunc("/products", h.Create).Methods("POST")
	r.HandleFunc("/products", h.Update).Methods("PUT")
	r.HandleFunc("/products/{id}", h.Delete).Methods("DELETE")
}
