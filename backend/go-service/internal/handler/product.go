package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
)

// ListProducts lists products with filters
// @Summary List products
// @Tags products
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param category query string false "Category filter"
// @Param keyword query string false "Search keyword"
// @Success 200 {object} Response{data=[]model.Product}
// @Router /products [get]
func (h *Handler) ListProducts(c *gin.Context) {
	var req model.ProductListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	products, total, err := h.productService.List(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(gin.H{
		"items": products,
		"total": total,
		"page":  req.Page,
		"page_size": req.PageSize,
	}))
}

// GetProduct gets a product by ID
// @Summary Get product details
// @Tags products
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} Response{data=model.Product}
// @Router /products/{id} [get]
func (h *Handler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, "invalid product ID"))
		return
	}

	product, err := h.productService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, NewErrorResponse(404, "product not found"))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(product))
}

// RecommendProducts recommends products for a user
// @Summary Get recommended products
// @Tags products
// @Produce json
// @Security BearerAuth
// @Param user_id query int true "User ID"
// @Param category query string false "Category filter"
// @Param limit query int false "Result limit" default(10)
// @Success 200 {object} Response{data=[]model.Product}
// @Router /products/recommend [get]
func (h *Handler) RecommendProducts(c *gin.Context) {
	var req model.RecommendRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	products, err := h.productService.Recommend(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(products))
}

// SearchProducts searches products using AI
// @Summary AI-powered product search
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.ProductSearchRequest true "Search request"
// @Success 200 {object} Response{data=[]model.Product}
// @Router /products/search [post]
func (h *Handler) SearchProducts(c *gin.Context) {
	var req model.ProductSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	products, err := h.productService.AISearch(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(products))
}

// CreateProduct creates a new product (merchant only)
// @Summary Create a new product
// @Tags merchant
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.CreateProductRequest true "Product data"
// @Success 200 {object} Response{data=model.Product}
// @Router /merchant/products [post]
func (h *Handler) CreateProduct(c *gin.Context) {
	merchantID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, NewErrorResponse(401, "unauthorized"))
		return
	}

	var req model.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	product, err := h.productService.Create(c.Request.Context(), merchantID.(int64), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(product))
}

// UpdateProduct updates a product (merchant only)
// @Summary Update a product
// @Tags merchant
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param request body model.UpdateProductRequest true "Update data"
// @Success 200 {object} Response{data=model.Product}
// @Router /merchant/products/{id} [put]
func (h *Handler) UpdateProduct(c *gin.Context) {
	merchantID, _ := c.Get("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, "invalid product ID"))
		return
	}

	var req model.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	product, err := h.productService.Update(c.Request.Context(), id, merchantID.(int64), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(product))
}

// DeleteProduct deletes a product (merchant only)
// @Summary Delete a product
// @Tags merchant
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} Response
// @Router /merchant/products/{id} [delete]
func (h *Handler) DeleteProduct(c *gin.Context) {
	merchantID, _ := c.Get("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, "invalid product ID"))
		return
	}

	if err := h.productService.Delete(c.Request.Context(), id, merchantID.(int64)); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(nil))
}

// GetMerchantAnalytics gets merchant analytics
// @Summary Get merchant analytics
// @Tags merchant
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /merchant/analytics [get]
func (h *Handler) GetMerchantAnalytics(c *gin.Context) {
	merchantID, _ := c.Get("user_id")

	analytics, err := h.productService.GetMerchantAnalytics(c.Request.Context(), merchantID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(analytics))
}

// GetTrends gets trending data (buyer only)
// @Summary Get trending data
// @Tags buyer
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /buyer/trends [get]
func (h *Handler) GetTrends(c *gin.Context) {
	trends, err := h.productService.GetTrends(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(trends))
}

// CreateSelection creates a buyer selection (buyer only)
// @Summary Create a buyer selection
// @Tags buyer
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body map[string]interface{} true "Selection data"
// @Success 200 {object} Response
// @Router /buyer/selections [post]
func (h *Handler) CreateSelection(c *gin.Context) {
	// Placeholder implementation
	c.JSON(http.StatusOK, NewSuccessResponse(gin.H{
		"message": "selection created successfully",
	}))
}
