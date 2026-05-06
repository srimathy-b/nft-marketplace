package middleware

import (
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Logger logs HTTP requests in Gin
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		req := c.Request
		res := c.Writer

		// Get or generate request ID
		requestID := req.Header.Get(constants.RequestIDKey)
		if requestID == "" {
			requestID = uuid.NewString()
		}

		// Set header + context
		res.Header().Set(constants.RequestIDKey, requestID)
		c.Set(constants.RequestIDKey, requestID)

		// Process request
		c.Next()

		// Log request details after processing
		latency := time.Since(start)

		logger.Info("HTTP Request",
			zap.String("request_id", requestID),
			zap.String("path", c.FullPath()), // matched route
			zap.String("method", req.Method),
			zap.String("uri", req.RequestURI),
			zap.String("remote_ip", c.ClientIP()),
			zap.Int("status", res.Status()),
			zap.Duration("latency", latency),
			zap.Int("bytes_out", res.Size()),
			zap.String("user_agent", req.UserAgent()),
		)
	}
}
