package repository

import (
	"context"

	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
	"gorm.io/gorm"
)

// ProductRepository handles product data access
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product
func (r *ProductRepository) Create(ctx context.Context, product *model.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// GetByID gets a product by ID
func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	return &product, err
}

// List lists products with filters
func (r *ProductRepository) List(ctx context.Context, req *model.ProductListRequest) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Product{})

	// Apply filters
	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}
	if req.MinPrice > 0 {
		query = query.Where("price >= ?", req.MinPrice)
	}
	if req.MaxPrice > 0 {
		query = query.Where("price <= ?", req.MaxPrice)
	}
	if req.Keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}

	// Get total count
	query.Count(&total)

	// Apply sorting
	orderBy := req.SortBy + " " + req.Order
	query = query.Order(orderBy)

	// Apply pagination
	offset := (req.Page - 1) * req.PageSize
	err := query.Offset(offset).Limit(req.PageSize).Find(&products).Error

	return products, total, err
}

// GetRecommended gets recommended products
func (r *ProductRepository) GetRecommended(ctx context.Context, req *model.RecommendRequest) ([]model.Product, error) {
	var products []model.Product
	query := r.db.WithContext(ctx).Where("status = ?", "active")

	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}

	// Simple recommendation: sort by sales and rating
	err := query.Order("sales DESC, rating DESC").Limit(req.Limit).Find(&products).Error
	return products, err
}

// Search searches products by keyword
func (r *ProductRepository) Search(ctx context.Context, keyword string, limit int) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%").
		Where("status = ?", "active").
		Order("sales DESC").
		Limit(limit).
		Find(&products).Error
	return products, err
}

// Update updates a product
func (r *ProductRepository) Update(ctx context.Context, id int64, updates map[string]interface{}) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).Model(&product).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

// Delete deletes a product
func (r *ProductRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.Product{}, id).Error
}

// DecrementStock decrements product stock
func (r *ProductRepository) DecrementStock(ctx context.Context, id int64, quantity int) error {
	return r.db.WithContext(ctx).Model(&model.Product{}).
		Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock - ?", quantity)).Error
}

// IncrementStock increments product stock
func (r *ProductRepository) IncrementStock(ctx context.Context, id int64, quantity int) error {
	return r.db.WithContext(ctx).Model(&model.Product{}).
		Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock + ?", quantity)).Error
}

// GetMerchantAnalytics gets analytics for a merchant
func (r *ProductRepository) GetMerchantAnalytics(ctx context.Context, merchantID int64) (map[string]interface{}, error) {
	var result struct {
		TotalProducts int
		TotalSales    int
		TotalRevenue  float64
	}

	r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("merchant_id = ?", merchantID).
		Select("COUNT(*) as total_products, SUM(sales) as total_sales, SUM(price * sales) as total_revenue").
		Scan(&result)

	return map[string]interface{}{
		"total_products": result.TotalProducts,
		"total_sales":    result.TotalSales,
		"total_revenue":  result.TotalRevenue,
	}, nil
}

// GetTrends gets trending data
func (r *ProductRepository) GetTrends(ctx context.Context) (map[string]interface{}, error) {
	var trendingProducts []model.Product
	r.db.WithContext(ctx).
		Where("status = ?", "active").
		Order("sales DESC").
		Limit(10).
		Find(&trendingProducts)

	var categories []string
	r.db.WithContext(ctx).
		Model(&model.Product{}).
		Distinct("category").
		Pluck("category", &categories)

	return map[string]interface{}{
		"trending_products": trendingProducts,
		"categories":        categories,
	}, nil
}
