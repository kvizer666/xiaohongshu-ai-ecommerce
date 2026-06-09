package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/repository"
)

// OrderService handles order business logic
type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
	redis       *redis.Client
}

// NewOrderService creates a new order service
func NewOrderService(
	orderRepo *repository.OrderRepository,
	productRepo *repository.ProductRepository,
	redis *redis.Client,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		redis:       redis,
	}
}

// Create creates a new order
func (s *OrderService) Create(ctx context.Context, userID int64, req *model.CreateOrderRequest) (*model.Order, error) {
	// Calculate total price and validate stock
	var totalPrice float64
	items := make([]model.OrderItem, 0, len(req.Items))

	for _, item := range req.Items {
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %d not found", item.ProductID)
		}

		if product.Stock < item.Quantity {
			return nil, fmt.Errorf("product %s out of stock", product.Name)
		}

		totalPrice += product.Price * float64(item.Quantity)
		items = append(items, model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})
	}

	// Generate order number
	orderNo := fmt.Sprintf("ORD%d%d", time.Now().Unix(), userID)

	// Create order
	order := &model.Order{
		OrderNo:    orderNo,
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     "pending",
		ShipAddr:   req.ShipAddr,
		Remark:     req.Remark,
	}

	if err := s.orderRepo.Create(ctx, order, items); err != nil {
		return nil, err
	}

	// Update product stock
	for _, item := range req.Items {
		s.productRepo.DecrementStock(ctx, item.ProductID, item.Quantity)
	}

	// Load items
	order.Items = items

	return order, nil
}

// List lists user's orders
func (s *OrderService) List(ctx context.Context, userID int64, page, pageSize int, status string) ([]model.Order, int64, error) {
	return s.orderRepo.ListByUserID(ctx, userID, page, pageSize, status)
}

// GetByID gets an order by ID
func (s *OrderService) GetByID(ctx context.Context, id, userID int64) (*model.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if order.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	return order, nil
}

// Cancel cancels an order
func (s *OrderService) Cancel(ctx context.Context, id, userID int64) error {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if order.UserID != userID {
		return fmt.Errorf("unauthorized")
	}

	if order.Status != "pending" {
		return fmt.Errorf("cannot cancel order with status: %s", order.Status)
	}

	now := time.Now()
	if err := s.orderRepo.UpdateStatus(ctx, id, "cancelled", &now); err != nil {
		return err
	}

	// Restore product stock
	for _, item := range order.Items {
		s.productRepo.IncrementStock(ctx, item.ProductID, item.Quantity)
	}

	return nil
}
