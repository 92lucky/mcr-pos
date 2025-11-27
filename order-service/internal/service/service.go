package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/92lucky/order-service/internal/model"
	"github.com/92lucky/order-service/internal/repository"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order model.Order) error
	GetOrder(ctx context.Context, id int) (*OrderDetail, error)
	GetAllOrders(ctx context.Context) ([]OrderDetail, error)
}

type orderService struct {
	repo           repository.OrderRepository
	productService string
}

func NewOrderService(repo repository.OrderRepository, productService string) OrderService {
	return &orderService{repo, productService}
}

type OrderDetail struct {
	Order   model.Order   `json:"order"`
	Product []model.Product `json:"products"`
}

func (s *orderService) CreateOrder(ctx context.Context, order model.Order) error {
	var total float64

	// Loop tiap product di order
	for _, p := range order.Products {
		product, err := s.getProduct(p.ID)
		if err != nil {
			return err
		}
		total += product.Price * float64(p.Quantity)
	}

	order.TotalPrice = total
	return s.repo.Create(ctx, order)
}

func (s *orderService) GetOrder(ctx context.Context, id int) (*OrderDetail, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var products []model.Product
	for _, p := range order.Products {
		product, err := s.getProduct(p.ID)
		if err != nil {
			continue
		}
		products = append(products, *product)
	}

	return &OrderDetail{Order: *order, Product: products}, nil
}

func (s *orderService) GetAllOrders(ctx context.Context) ([]OrderDetail, error) {
	orders, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var details []OrderDetail
	for _, order := range orders {
		var products []model.Product
		for _, p := range order.Products {
			product, err := s.getProduct(p.ID)
			if err != nil {
				continue
			}
			products = append(products, *product)
		}
		details = append(details, OrderDetail{Order: order, Product: products})
	}
	return details, nil
}

func (s *orderService) getProduct(productID int) (*model.Product, error) {
	url := fmt.Sprintf("%s/products/%d", s.productService, productID)
	fmt.Println("Requesting product:", url)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call product service: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Product service response:", string(body))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned status %d: %s", resp.StatusCode, string(body))
	}

	var product model.Product
	if err := json.Unmarshal(body, &product); err != nil {
		return nil, fmt.Errorf("failed to decode product JSON: %w", err)
	}

	return &product, nil
}
