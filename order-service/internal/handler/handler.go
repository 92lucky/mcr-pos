package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	dto "github.com/92lucky/order-service/internal/dto/event"
	"github.com/92lucky/order-service/internal/event"
	"github.com/92lucky/order-service/internal/model"
	"github.com/92lucky/order-service/internal/service"
	"github.com/gorilla/mux"
)

type OrderHandler struct {
	service service.OrderService
}

func NewOrderHandler(service service.OrderService) *OrderHandler {
	return &OrderHandler{service}
}

// before rabbit setup
// func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")

// 	// Baca body request untuk debug
// 	body, _ := io.ReadAll(r.Body)
// 	fmt.Println("RAW BODY:", string(body))

// 	// Kembalikan body agar bisa dibaca ulang oleh json.Decoder
// 	r.Body = io.NopCloser(bytes.NewBuffer(body))

// 	var order model.Order
// 	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
// 		fmt.Println("JSON ERROR:", err)
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}

// 	fmt.Printf("Decoded order: %+v\n", order)

// 	// Proses simpan order ke database
// 	if err := h.service.CreateOrder(r.Context(), order); err != nil {
// 		fmt.Println("DB ERROR:", err)
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}

// 	// Beri respons JSON ke client
// 	w.WriteHeader(http.StatusCreated)
// 	json.NewEncoder(w).Encode(map[string]string{
// 		"message": "Order created successfully",
// 	})
// }


// CreateOrder godoc
// @Summary Create new order
// @Description Buat order baru
// @Tags Orders
// @Accept json
// @Produce json
// @Param order body api.CreateOrderRequest true "Order data"
// @Success 201 {object} api.CreateOrderResponse
// @Router /orders [post]
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Baca body request
	body, _ := io.ReadAll(r.Body)
	fmt.Println("RAW BODY:", string(body))
	r.Body = io.NopCloser(bytes.NewBuffer(body))

	// Decode ke model internal
	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		fmt.Println("JSON ERROR:", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Printf("Decoded order: %+v\n", order)

	// Simpan ke database via service
	if err := h.service.CreateOrder(r.Context(), order); err != nil {
		fmt.Println("DB ERROR:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// --- Mapping ke DTO sebelum publish ---
	orderMsg := dto.OrderMessage{
		ID:         order.ID,
		Customer:   order.Customer,
		Products:   make([]dto.ProductDTO, len(order.Products)),
		TotalPrice: order.TotalPrice,
		CreatedAt:  order.CreatedAt,
	}
	
	for i, p := range order.Products {
		orderMsg.Products[i] = dto.ProductDTO{
			ID:    p.ID,
			Name:  p.Name,
			Price: p.Price,
		}
	}

	// Marshal DTO & publish ke RabbitMQ
	msgBody, err := json.Marshal(orderMsg)
	if err != nil {
		fmt.Println("Marshal DTO ERROR:", err)
		http.Error(w, "Failed to prepare message", http.StatusInternalServerError)
		return
	}

	event.Publish("order_queue", msgBody)

	// Respons ke client
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Order created and sent via RabbitMQ",
	})
}


// GetOrder godoc
// @Summary Get order by ID
// @Description Ambil order berdasarkan ID
// @Tags Orders
// @Accept json
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} api.GetByIDResponse
// @Failure 404 {object} map[string]string
// @Router /orders/{id} [get]
func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	orderDetail, err := h.service.GetOrder(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(orderDetail)
}

func (h *OrderHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	orders, err := h.service.GetAllOrders(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(orders)
}



