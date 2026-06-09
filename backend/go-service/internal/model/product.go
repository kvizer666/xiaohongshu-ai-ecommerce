package model

import (
	"time"

	"gorm.io/gorm"
)

// Product represents a product in the system
type Product struct {
	ID          int64          `gorm:"primarykey" json:"id"`
	MerchantID  int64          `gorm:"not null;index" json:"merchant_id"`
	Name        string         `gorm:"size:200;not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Category    string         `gorm:"size:50;index" json:"category"`
	Price       float64        `gorm:"not null" json:"price"`
	OrigPrice   float64        `json:"orig_price"`
	Stock       int            `gorm:"not null;default:0" json:"stock"`
	Sales       int            `gorm:"default:0" json:"sales"`
	Rating      float64        `gorm:"default:5.0" json:"rating"`
	ImageURLs   string         `gorm:"type:text" json:"image_urls"` // JSON array stored as string
	Tags        string         `gorm:"type:text" json:"tags"`       // JSON array stored as string
	Status      string         `gorm:"size:20;default:'active'" json:"status"` // active, inactive, soldout
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// ProductListRequest is the request for listing products
type ProductListRequest struct {
	Page     int     `form:"page,default=1" binding:"min=1"`
	PageSize int     `form:"page_size,default=20" binding:"min=1,max=100"`
	Category string  `form:"category"`
	MinPrice float64 `form:"min_price"`
	MaxPrice float64 `form:"max_price"`
	Keyword  string  `form:"keyword"`
	SortBy   string  `form:"sort_by,default=created_at"` // created_at, price, sales, rating
	Order    string  `form:"order,default=desc"`         // asc, desc
}

// ProductSearchRequest is the request for AI-powered product search
type ProductSearchRequest struct {
	Query    string `json:"query" binding:"required"`
	Category string `json:"category"`
	Limit    int    `json:"limit,default=10" binding:"min=1,max=50"`
}

// CreateProductRequest is the request for creating a product
type CreateProductRequest struct {
	Name        string   `json:"name" binding:"required,min=1,max=200"`
	Description string   `json:"description" binding:"max=5000"`
	Category    string   `json:"category" binding:"required"`
	Price       float64  `json:"price" binding:"required,gt=0"`
	OrigPrice   float64  `json:"orig_price"`
	Stock       int      `json:"stock" binding:"required,gte=0"`
	ImageURLs   []string `json:"image_urls" binding:"required,min=1"`
	Tags        []string `json:"tags"`
}

// UpdateProductRequest is the request for updating a product
type UpdateProductRequest struct {
	Name        *string   `json:"name" binding:"omitempty,min=1,max=200"`
	Description *string   `json:"description" binding:"omitempty,max=5000"`
	Category    *string   `json:"category"`
	Price       *float64  `json:"price" binding:"omitempty,gt=0"`
	OrigPrice   *float64  `json:"orig_price"`
	Stock       *int      `json:"stock" binding:"omitempty,gte=0"`
	ImageURLs   *[]string `json:"image_urls"`
	Tags        *[]string `json:"tags"`
	Status      *string   `json:"status" binding:"omitempty,oneof=active inactive soldout"`
}

// RecommendRequest is the request for product recommendation
type RecommendRequest struct {
	UserID   int64  `form:"user_id" binding:"required"`
	Category string `form:"category"`
	Limit    int    `form:"limit,default=10" binding:"min=1,max=50"`
}
