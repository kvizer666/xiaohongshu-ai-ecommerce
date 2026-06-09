package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/repository"
)

// ProductService handles product business logic
type ProductService struct {
	repo  *repository.ProductRepository
	redis *redis.Client
}

// NewProductService creates a new product service
func NewProductService(repo *repository.ProductRepository, redis *redis.Client) *ProductService {
	return &ProductService{
		repo:  repo,
		redis: redis,
	}
}

// List lists products with filters
func (s *ProductService) List(ctx context.Context, req *model.ProductListRequest) ([]model.Product, int64, error) {
	return s.repo.List(ctx, req)
}

// GetByID gets a product by ID
func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	// Try cache first
	cacheKey := fmt.Sprintf("product:%d", id)
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var product model.Product
		if err := json.Unmarshal([]byte(cached), &product); err == nil {
			return &product, nil
		}
	}

	// Get from database
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache it
	data, _ := json.Marshal(product)
	s.redis.Set(ctx, cacheKey, data, 3600) // 1 hour

	return product, nil
}

// Recommend recommends products for a user
func (s *ProductService) Recommend(ctx context.Context, req *model.RecommendRequest) ([]model.Product, error) {
	// Check cache
	cacheKey := fmt.Sprintf("recommend:%d:%s", req.UserID, req.Category)
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var products []model.Product
		if err := json.Unmarshal([]byte(cached), &products); err == nil {
			return products, nil
		}
	}

	// Get recommendations (simple version - can be enhanced with AI)
	products, err := s.repo.GetRecommended(ctx, req)
	if err != nil {
		return nil, err
	}

	// Cache results
	data, _ := json.Marshal(products)
	s.redis.Set(ctx, cacheKey, data, 600) // 10 minutes

	return products, nil
}

// AISearch performs AI-powered product search
func (s *ProductService) AISearch(ctx context.Context, req *model.ProductSearchRequest) ([]model.Product, error) {
	// TODO: Call AI service for semantic search
	// For now, fall back to simple keyword search
	return s.repo.Search(ctx, req.Query, req.Limit)
}

// Create creates a new product
func (s *ProductService) Create(ctx context.Context, merchantID int64, req *model.CreateProductRequest) (*model.Product, error) {
	imageURLs, _ := json.Marshal(req.ImageURLs)
	tags, _ := json.Marshal(req.Tags)

	product := &model.Product{
		MerchantID:  merchantID,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Price:       req.Price,
		OrigPrice:   req.OrigPrice,
		Stock:       req.Stock,
		ImageURLs:   string(imageURLs),
		Tags:        string(tags),
		Status:      "active",
	}

	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// Update updates a product
func (s *ProductService) Update(ctx context.Context, id, merchantID int64, req *model.UpdateProductRequest) (*model.Product, error) {
	// Verify ownership
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if product.MerchantID != merchantID {
		return nil, fmt.Errorf("unauthorized")
	}

	// Build updates map
	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}
	if req.Stock != nil {
		updates["stock"] = *req.Stock
	}
	// Add more fields as needed

	updated, err := s.repo.Update(ctx, id, updates)
	if err != nil {
		return nil, err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%d", id)
	s.redis.Del(ctx, cacheKey)

	return updated, nil
}

// Delete deletes a product
func (s *ProductService) Delete(ctx context.Context, id, merchantID int64) error {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if product.MerchantID != merchantID {
		return fmt.Errorf("unauthorized")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%d", id)
	s.redis.Del(ctx, cacheKey)

	return nil
}

// GetMerchantAnalytics gets analytics for a merchant
func (s *ProductService) GetMerchantAnalytics(ctx context.Context, merchantID int64) (map[string]interface{}, error) {
	return s.repo.GetMerchantAnalytics(ctx, merchantID)
}

// GetTrends gets trending data
func (s *ProductService) GetTrends(ctx context.Context) (map[string]interface{}, error) {
	return s.repo.GetTrends(ctx)
}
