package middleware

import (
	"net/http"
	"nft-marketplace/config"
	"nft-marketplace/pkg/logger"
	"time"

	"github.com/didip/tollbooth/v7"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RateLimit - limit
func RateLimit(cfg *config.Config) gin.HandlerFunc {
	requestsPerSecond := cfg.RateLimitConfig.Requests / cfg.RateLimitConfig.Duration.Seconds()

	logger.Info("Rate limiting setup",
		zap.Float64("requests", cfg.RateLimitConfig.Requests),
		zap.Duration("duration", cfg.RateLimitConfig.Duration),
		zap.Float64("requests_per_second", requestsPerSecond),
	)

	lim := tollbooth.NewLimiter(requestsPerSecond, nil)
	lim.SetTokenBucketExpirationTTL(cfg.RateLimitConfig.Duration)

	// Detect client IP behind proxies
	lim.SetIPLookups([]string{"X-Forwarded-For", "X-Real-IP", "RemoteAddr"})

	// JSON response on limit exceed
	lim.SetMessage(`{"error": "Too many requests"}`)
	lim.SetMessageContentType("application/json")
	lim.SetStatusCode(http.StatusTooManyRequests)

	// Logging when blocked
	lim.SetOnLimitReached(func(w http.ResponseWriter, r *http.Request) {
		clientIP := r.Header.Get("X-Forwarded-For")
		if clientIP == "" {
			clientIP = r.Header.Get("X-Real-IP")
		}
		if clientIP == "" {
			clientIP = r.RemoteAddr
		}

		logger.Warn("Rate limit exceeded",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("client_ip", clientIP),
			zap.Time("timestamp", time.Now()),
		)
	})

	return func(c *gin.Context) {
		httpError := tollbooth.LimitByRequest(lim, c.Writer, c.Request)
		if httpError != nil {
			// Trigger OnLimitReached callback
			lim.ExecOnLimitReached(c.Writer, c.Request)

			// Return 429 response
			c.Writer.Header().Set("Content-Type", lim.GetMessageContentType())
			c.Writer.WriteHeader(httpError.StatusCode)
			_, _ = c.Writer.Write([]byte(httpError.Message))
			c.Abort()
			return
		}

		// Continue if not rate-limited
		c.Next()
	}
}
