package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/92lucky/product-service/internal/cache"
	"github.com/92lucky/product-service/internal/event"
	"github.com/92lucky/product-service/internal/model"
	"github.com/92lucky/product-service/internal/service"
	"github.com/gorilla/mux"
	"github.com/rabbitmq/amqp091-go"
)

type ProductHandler struct {
	service service.ProductService
}

func NewProductHandler(service service.ProductService) *ProductHandler {
	return &ProductHandler{service}
}

func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAllProducts(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(products)
}

// without redis
// func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
// 	id, _ := strconv.Atoi(mux.Vars(r)["id"])
// 	product, err := h.service.GetProduct(r.Context(), id)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusNotFound)
// 		return
// 	}
// 	json.NewEncoder(w).Encode(product)
// }

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(mux.Vars(r)["id"])
    cacheKey := fmt.Sprintf("product:%d", id)

    // 1️⃣ Cek Redis
    val, err := cache.RedisClient.Get(cache.Ctx, cacheKey).Result()
    if err == nil {
        // Cache hit
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(val))
        return
    }

    // 2️⃣ Cache miss → ambil dari DB
    product, err := h.service.GetProduct(r.Context(), id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }

    // 3️⃣ Simpan ke Redis
    data, _ := json.Marshal(product)
    cache.RedisClient.Set(cache.Ctx, cacheKey, data, time.Hour)

    // 4️⃣ Return response
    w.Header().Set("Content-Type", "application/json")
    w.Write(data)
}


func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var product model.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateProduct(r.Context(), product); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Hapus cache
	cache.RedisClient.Del(cache.Ctx, "products:all")
	cache.RedisClient.Del(cache.Ctx, fmt.Sprintf("product:%d", product.ID))

	// Langsung Publish via GetChannel()
	ch := event.GetChannel()
	body, _ := json.Marshal(product)

	q, err := ch.QueueDeclare(
		"product_create",
		true,  false, false, false, nil,
	)
	if err != nil {
		log.Println("❌ Failed to declare queue:", err)
	} else {
		if err := ch.Publish(
			"", q.Name, false, false,
			amqp091.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		); err != nil {
			log.Println("❌ Failed to publish message:", err)
		} else {
			log.Println("✅ Published message to queue:", q.Name)
		}
	}

	w.WriteHeader(http.StatusCreated)
}



func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	var product model.Product
	json.NewDecoder(r.Body).Decode(&product)
	err := h.service.UpdateProduct(r.Context(), product)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	err := h.service.DeleteProduct(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
