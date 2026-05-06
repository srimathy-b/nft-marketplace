package handlers

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"nft-marketplace/internal/models"
	"nft-marketplace/internal/services"
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/logger"
	"nft-marketplace/pkg/utils"
	"strconv"
)

type AuditHandler struct {
	auditService *services.AuditService
}

func NewAuditHandler(svc *services.AuditService) *AuditHandler {
	return &AuditHandler{auditService: svc}
}

// ListAuditLogs godoc
// @Summary      List audit logs
// @Description  Retrieve audit logs filtered by entity_type, entity_id, and date range
// @Tags         Audit
// @Produce      json
// @Param        entity_type query string false "Entity type filter"
// @Param        entity_id   query string false "Entity ID filter"
// @Param        from        query string false "From date (YYYY-MM-DD)"
// @Param        to          query string false "To date (YYYY-MM-DD)"
// @Param        page        query int    false "Page number"
// @Param        page_size   query int    false "Page size"
// @Success      200 {object} utils.ResponseBody{Data=models.PaginationResponse}
// @Failure      500 {object} utils.ErrorResponseBody
// @Router       /audit [get]
// @Security     BearerAuth
func (h *AuditHandler) ListAuditLogs(c *gin.Context) {
	logger.Info("AuditHandler: ListAuditLogs started")
	defer logger.Info("AuditHandler: ListAuditLogs ended")

	// Query parameters
	entityType := c.Query("entity_type")
	entityID := c.Query("entity_id")
	fromDate := c.Query("from")
	toDate := c.Query("to")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	req := models.AuditQueryRequest{
		EntityType: entityType,
		EntityID:   entityID,
		FromDate:   fromDate,
		ToDate:     toDate,
		Page:       page,
		PageSize:   pageSize,
	}

	resp, err := h.auditService.ListAuditLogs(c.Request.Context(), req)
	if err != nil {
		logger.Error("AuditHandler: ListAuditLogs failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusInternalServerError,
			Message: "failed to fetch audit logs",
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseBody{
		Status:  constants.StatusSuccess,
		Code:    http.StatusOK,
		Message: "audit logs fetched successfully",
		Data:    resp,
	})
}
