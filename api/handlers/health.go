package handlers

import (
	"net/http"
	"nft-marketplace/config"
	"nft-marketplace/internal/db"
	"nft-marketplace/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	StatusOK          = "ok"
	StatusDegraded    = "degraded"
	StatusError       = "error"
	StatusUnavailable = "unavailable"
	StatusReady       = "ready"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	db     *db.Database
	Config *config.Config
}

// NewHealthHandler creates a new health check handler
func NewHealthHandler(db *db.Database, cfg *config.Config) *HealthHandler {
	return &HealthHandler{
		db:     db,
		Config: cfg,
	}
}

// StatusResponse - Response model
type StatusResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
	Message   string `json:"message"`
}

// HealthCheck handles GET /health
// Always returns 200 OK. Status can be "ok" or "degraded"
// @Summary     Health check
// @Description Returns server health status
// @Tags        Health
// @Accept      */*
// @Produce     json
// @Success     200 {object} StatusResponse
// @Failure     200 {object} StatusResponse
// @Router      /health [get]
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	timestamp := time.Now().UTC().Format(time.RFC3339)

	response := StatusResponse{
		Status:    StatusOK,
		Version:   "1",
		Timestamp: timestamp,
		Message:   StatusOK,
	}

	if err := h.db.Ping(ctx); err != nil {
		logger.Error("Health check: DB ping failed", zap.Error(err))
		response.Status = StatusDegraded
		response.Message = StatusError
		c.JSON(http.StatusOK, response) // degraded → 200 OK
		return
	}

	logger.Debug("Health check passed", zap.String("timestamp", timestamp))
	c.JSON(http.StatusOK, response)
}

// ReadinessCheck handles GET /ready
// Returns 503 if the service is not ready
// @Summary     Readiness check
// @Description Checks if the application is ready to serve traffic
// @Tags        Health
// @Accept      */*
// @Produce     json
// @Success     200 {object} StatusResponse
// @Failure     503 {object} StatusResponse
// @Router      /ready [get]
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	ctx := c.Request.Context()
	timestamp := time.Now().UTC().Format(time.RFC3339)

	if err := h.db.Ping(ctx); err != nil {
		logger.Error("Readiness check failed", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, StatusResponse{
			Status:    StatusUnavailable,
			Version:   "1",
			Timestamp: timestamp,
			Message:   "database not reachable",
		})
		return
	}

	logger.Info("Readiness check passed", zap.String("timestamp", timestamp))
	c.JSON(http.StatusOK, StatusResponse{
		Status:    StatusReady,
		Version:   "1",
		Timestamp: timestamp,
		Message:   "service is ready",
	})
}
