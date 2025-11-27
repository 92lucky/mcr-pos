package tests

import (
	"context"
	"testing"

	"github.com/92lucky/product-service/internal/model"
	"github.com/92lucky/product-service/internal/repository"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func setupDB(t *testing.T) *sqlx.DB {
	db, err := sqlx.Connect("postgres", "host=localhost port=5432 user=postgres dbname=mcr_product sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}
	// Hapus semua data agar fresh setiap test
	db.Exec("TRUNCATE TABLE products RESTART IDENTITY CASCADE")
	return db
}

func TestProductRepositoryIntegration(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	repo := repository.NewProductRepository(db)
	ctx := context.Background()

	// --- Create ---
	product := model.Product{
		Name:     "Product A",
		Price:    100,
		Quantity: 10,
	}
	err := repo.Create(ctx, product)
	assert.NoError(t, err)

	// --- GetAll ---
	products, err := repo.GetAll(ctx)
	assert.NoError(t, err)
	assert.Len(t, products, 1)
	assert.Equal(t, "Product A", products[0].Name)

	// --- GetByID ---
	p, err := repo.GetByID(ctx, products[0].ID)
	assert.NoError(t, err)
	assert.Equal(t, "Product A", p.Name)

	// --- Update ---
	p.Name = "Product A Updated"
	p.Price = 150
	p.Quantity = 5
	err = repo.Update(ctx, *p)
	assert.NoError(t, err)

	// --- GetByID after Update ---
	p2, err := repo.GetByID(ctx, p.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Product A Updated", p2.Name)
	assert.Equal(t, 150.0, p2.Price)
	assert.Equal(t, 5, p2.Quantity)

	// --- Delete ---
	err = repo.Delete(ctx, p.ID)
	assert.NoError(t, err)

	// --- GetAll after Delete ---
	productsAfterDelete, err := repo.GetAll(ctx)
	assert.NoError(t, err)
	assert.Len(t, productsAfterDelete, 0)
}

