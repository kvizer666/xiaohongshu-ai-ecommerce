package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/handler"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/middleware"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/repository"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/service"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/pkg/config"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/pkg/logger"
)

// @title 小红书AI电商平台 API
// @version 1.0
// @description AI驱动的内容电商全链路系统
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logger.Init(cfg.Log.Level)

	// Initialize database
	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// Initialize Redis
	rdb, err := config.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Failed to init Redis: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, rdb)
	productService := service.NewProductService(productRepo, rdb)
	orderService := service.NewOrderService(orderRepo, productRepo, rdb)

	// Initialize handlers
	h := handler.NewHandler(userService, productService, orderService)

	// Setup router
	r := setupRouter(h, cfg)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Info("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(h *handler.Handler, cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
		}

		// Protected routes
		authorized := v1.Group("")
		authorized.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// User routes
			users := authorized.Group("/users")
			{
				users.GET("/me", h.GetCurrentUser)
				users.PUT("/me", h.UpdateProfile)
			}

			// Product routes
			products := authorized.Group("/products")
			{
				products.GET("", h.ListProducts)
				products.GET("/:id", h.GetProduct)
				products.GET("/recommend", h.RecommendProducts)
				products.POST("/search", h.SearchProducts)
			}

			// Order routes
			orders := authorized.Group("/orders")
			{
				orders.POST("", h.CreateOrder)
				orders.GET("", h.ListOrders)
				orders.GET("/:id", h.GetOrder)
				orders.PUT("/:id/cancel", h.CancelOrder)
			}

			// Merchant routes (only for merchants)
			merchant := authorized.Group("/merchant")
			merchant.Use(middleware.RoleMiddleware("merchant"))
			{
				merchant.POST("/products", h.CreateProduct)
				merchant.PUT("/products/:id", h.UpdateProduct)
				merchant.DELETE("/products/:id", h.DeleteProduct)
				merchant.GET("/analytics", h.GetMerchantAnalytics)
			}

			// Buyer routes (only for buyers)
			buyer := authorized.Group("/buyer")
			buyer.Use(middleware.RoleMiddleware("buyer"))
			{
				buyer.GET("/trends", h.GetTrends)
				buyer.POST("/selections", h.CreateSelection)
			}
		}
	}

	// Swagger documentation
	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
