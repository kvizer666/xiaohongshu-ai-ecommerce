package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
)

// Register handles user registration
// @Summary Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.RegisterRequest true "Registration request"
// @Success 200 {object} Response{data=model.LoginResponse}
// @Failure 400 {object} Response
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	resp, err := h.userService.Register(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(resp))
}

// Login handles user login
// @Summary User login
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "Login request"
// @Success 200 {object} Response{data=model.LoginResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	resp, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, NewErrorResponse(401, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(resp))
}

// GetCurrentUser returns the current logged-in user's profile
// @Summary Get current user profile
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response{data=model.UserProfile}
// @Failure 401 {object} Response
// @Router /users/me [get]
func (h *Handler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, NewErrorResponse(401, "unauthorized"))
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID.(int64))
	if err != nil {
		c.JSON(http.StatusNotFound, NewErrorResponse(404, "user not found"))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(user.ToProfile()))
}

// UpdateProfile updates the current user's profile
// @Summary Update user profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body map[string]interface{} true "Update fields"
// @Success 200 {object} Response{data=model.UserProfile}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /users/me [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, NewErrorResponse(401, "unauthorized"))
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	user, err := h.userService.Update(c.Request.Context(), userID.(int64), updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(user.ToProfile()))
}
