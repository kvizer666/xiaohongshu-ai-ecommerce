package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
)

// CreateOrder creates a new order
// @Summary Create a new order
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.CreateOrderRequest true "Order data"
// @Success 200 {object} Response{data=model.Order}
// @Router /orders [post]
func (h *Handler) CreateOrder(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, NewErrorResponse(401, "unauthorized"))
		return
	}

	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	order, err := h.orderService.Create(c.Request.Context(), userID.(int64), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(order))
}

// ListOrders lists user's orders
// @Summary List user orders
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param status query string false "Order status filter"
// @Success 200 {object} Response
// @Router /orders [get]
func (h *Handler) ListOrders(c *gin.Context) {
	userID, _ := c.Get("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")

	orders, total, err := h.orderService.List(c.Request.Context(), userID.(int64), page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(gin.H{
		"items":     orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

// GetOrder gets an order by ID
// @Summary Get order details
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Success 200 {object} Response{data=model.Order}
// @Router /orders/{id} [get]
func (h *Handler) GetOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, "invalid order ID"))
		return
	}

	order, err := h.orderService.GetByID(c.Request.Context(), id, userID.(int64))
	if err != nil {
		c.JSON(http.StatusNotFound, NewErrorResponse(404, "order not found"))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(order))
}

// CancelOrder cancels an order
// @Summary Cancel an order
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Success 200 {object} Response
// @Router /orders/{id}/cancel [put]
func (h *Handler) CancelOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, "invalid order ID"))
		return
	}

	if err := h.orderService.Cancel(c.Request.Context(), id, userID.(int64)); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(nil))
}
