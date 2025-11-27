package repository

import (
	"context"

	"github.com/92lucky/product-service/internal/model"
	"github.com/jmoiron/sqlx"
)

type ProductRepository interface {
	GetAll(ctx context.Context) ([]model.Product, error)
	GetByID(ctx context.Context, id int) (*model.Product, error)
	Create(ctx context.Context, product model.Product) error
	Update(ctx context.Context, product model.Product) error
	Delete(ctx context.Context, id int) error
}

type productRepo struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) ProductRepository {
	return &productRepo{db}
}

func (r *productRepo) GetAll(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	err := r.db.SelectContext(ctx, &products, "SELECT * FROM products")
	return products, err
}

func (r *productRepo) GetByID(ctx context.Context, id int) (*model.Product, error) {
	var product model.Product
	err := r.db.GetContext(ctx, &product, "SELECT * FROM products WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepo) Create(ctx context.Context, product model.Product) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO products (name, price, quantity) VALUES ($1, $2, $3)",
		product.Name, product.Price, product.Quantity)
	return err
}

func (r *productRepo) Update(ctx context.Context, product model.Product) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE products SET name=$1, price=$2, quantity=$3 WHERE id=$4",
		product.Name, product.Price, product.Quantity, product.ID)
	return err
}

func (r *productRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id=$1", id)
	return err
}
