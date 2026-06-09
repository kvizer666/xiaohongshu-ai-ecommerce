package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/pkg/logger"
)

// Logger is a middleware that logs HTTP requests
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		logger.Info("[%d] %s %s | %v | %s",
			statusCode,
			c.Request.Method,
			path,
			duration,
			c.ClientIP(),
		)
	}
}
