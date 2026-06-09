package handler

import (
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/service"
)

// Handler holds all the service dependencies
type Handler struct {
	userService    *service.UserService
	productService *service.ProductService
	orderService   *service.OrderService
}

// NewHandler creates a new handler
func NewHandler(
	userService *service.UserService,
	productService *service.ProductService,
	orderService *service.OrderService,
) *Handler {
	return &Handler{
		userService:    userService,
		productService: productService,
		orderService:   orderService,
	}
}

// Response is the standard API response structure
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewSuccessResponse creates a successful response
func NewSuccessResponse(data interface{}) Response {
	return Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

// NewErrorResponse creates an error response
func NewErrorResponse(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
	}
}
