package routes

import (
	"github.com/92lucky/order-service/internal/handler"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func RegisterOrderRoutes(r *mux.Router, h *handler.OrderHandler) {
	r.HandleFunc("/orders", h.GetAll).Methods("GET")
	r.HandleFunc("/orders/{id}", h.GetByID).Methods("GET")
	r.HandleFunc("/orders", h.Create).Methods("POST")

	 // Swagger UI
	 r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
}
