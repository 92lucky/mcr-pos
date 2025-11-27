package service

import (
	"context"
	"encoding/json"

	"github.com/92lucky/product-service/internal/model"
	"github.com/92lucky/product-service/internal/repository"
)

type ProductService interface {
	GetAllProducts(ctx context.Context) ([]model.Product, error)
	GetProduct(ctx context.Context, id int) (*model.Product, error)
	CreateProduct(ctx context.Context, product model.Product) error
	UpdateProduct(ctx context.Context, product model.Product) error
	DeleteProduct(ctx context.Context, id int) error
	ProcessOrderFromQueue(msg []byte) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo}
}

func (s *productService) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	return s.repo.GetAll(ctx)
}

func (s *productService) GetProduct(ctx context.Context, id int) (*model.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *productService) CreateProduct(ctx context.Context, product model.Product) error {
	return s.repo.Create(ctx, product)
}

func (s *productService) UpdateProduct(ctx context.Context, product model.Product) error {
	return s.repo.Update(ctx, product)
}

func (s *productService) DeleteProduct(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}


func (s *productService) ProcessOrderFromQueue(msg []byte) error {
    var order model.Product
    if err := json.Unmarshal(msg, &order); err != nil {
        return err
    }

    // Contoh: simpan order info ke tabel product (atau log)
    product := model.Product{
        Name:  order.Name,
        Price: order.Price,
    }
    return s.repo.Create(context.Background(), product)
}
