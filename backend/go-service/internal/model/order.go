package model

import (
	"time"

	"gorm.io/gorm"
)

// Order represents an order in the system
type Order struct {
	ID         int64          `gorm:"primarykey" json:"id"`
	OrderNo    string         `gorm:"uniqueIndex;size:50;not null" json:"order_no"`
	UserID     int64          `gorm:"not null;index" json:"user_id"`
	TotalPrice float64        `gorm:"not null" json:"total_price"`
	Status     string         `gorm:"size:20;not null;default:'pending'" json:"status"` // pending, paid, shipped, completed, cancelled
	PayMethod  string         `gorm:"size:20" json:"pay_method"`
	ShipAddr   string         `gorm:"type:text" json:"ship_addr"`
	Remark     string         `gorm:"size:500" json:"remark"`
	PaidAt     *time.Time     `json:"paid_at"`
	ShippedAt  *time.Time     `json:"shipped_at"`
	CompletedAt *time.Time    `json:"completed_at"`
	CancelledAt *time.Time    `json:"cancelled_at"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	Items      []OrderItem    `gorm:"foreignKey:OrderID" json:"items"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        int64     `gorm:"primarykey" json:"id"`
	OrderID   int64     `gorm:"not null;index" json:"order_id"`
	ProductID int64     `gorm:"not null;index" json:"product_id"`
	Quantity  int       `gorm:"not null" json:"quantity"`
	Price     float64   `gorm:"not null" json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateOrderRequest is the request for creating an order
type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
	ShipAddr string          `json:"ship_addr" binding:"required"`
	Remark   string          `json:"remark" binding:"max=500"`
}

// OrderItemRequest represents an item in the order creation request
type OrderItemRequest struct {
	ProductID int64 `json:"product_id" binding:"required"`
	Quantity  int   `json:"quantity" binding:"required,min=1"`
}
