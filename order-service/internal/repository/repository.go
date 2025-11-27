package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/92lucky/order-service/internal/model"
	"github.com/jmoiron/sqlx"
)

type OrderRepository interface {
	Create(ctx context.Context, order model.Order) error
	GetByID(ctx context.Context, id int) (*model.Order, error)
	GetAll(ctx context.Context) ([]model.Order, error)
}

type orderRepo struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) OrderRepository {
	return &orderRepo{db}
}

func (r *orderRepo) Create(ctx context.Context, order model.Order) error {
    if len(order.Products) == 0 {
        return fmt.Errorf("order must have at least one product")
    }

    // hitung total price jika belum di-set
    if order.TotalPrice == 0 {
        order.TotalPrice = float64(order.Products[0].Quantity) * order.Products[0].Price
    }

    _, err := r.db.ExecContext(ctx,
        "INSERT INTO orders (product_id, quantity, total_price, created_at) VALUES ($1,$2,$3,$4)",
        order.Products[0].ID,
        order.Products[0].Quantity,
        order.TotalPrice,
        time.Now(),
    )
    return err
}


func (r *orderRepo) GetByID(ctx context.Context, id int) (*model.Order, error) {
	var order model.Order
	err := r.db.GetContext(ctx, &order, "SELECT * FROM orders WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepo) GetAll(ctx context.Context) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.SelectContext(ctx, &orders, "SELECT * FROM orders")
	return orders, err
}

