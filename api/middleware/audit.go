package middleware

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"nft-marketplace/internal/db"
	"nft-marketplace/internal/models"
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/logger"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuditMiddleware - captures request/response metadata and stores audit logs directly in DB
func AuditMiddleware(database *db.Database) gin.HandlerFunc {
	//val, exists := c.Get(constants.UserInfoContextKey)
	//if !exists {
	//	c.JSON(http.StatusForbidden, utils.ResponseBody{Status: constants.StatusFailure, Code: http.StatusForbidden, Message: "userinfo missing", Data: nil})
	//	c.Abort()
	//	return
	//}
	//
	//userInfo, ok := val.(*models.UserInfo)
	//if !ok || userInfo == nil {
	//	c.JSON(http.StatusForbidden, utils.ResponseBody{Status: constants.StatusFailure, Code: http.StatusForbidden, Message: "invalid userinfo", Data: nil})
	//	c.Abort()
	//	return
	//}

	// Simulate user info (in real app, get from context/session)
	userInfo := models.UserInfo{
		UserID:   "1",
		UserName: "Admin",
		UserRole: "Admin",
	}

	// Define paths you want to skip from audit
	skipAudit := map[string]bool{
		constants.API + constants.GetAppConfigEndpoint:  true,
		constants.API + constants.ListAppConfigEndpoint: true,
	}

	return func(c *gin.Context) {
		if skipAudit[c.FullPath()] {
			c.Next()
			return
		}

		// Capture request body (skip multipart)
		req := c.Request
		contentType := req.Header.Get("Content-Type")
		isMultipart := strings.HasPrefix(contentType, "multipart/form-data")

		var bodyBytes []byte
		var payload map[string]interface{}
		var metaData []byte

		if !isMultipart {
			if req.Body != nil {
				bodyBytes, _ = io.ReadAll(req.Body)
				req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) // restore body
				_ = json.Unmarshal(bodyBytes, &payload)
				metaData, _ = json.Marshal(payload)
			}
		} else {
			if err := req.ParseMultipartForm(10 << 20); err == nil {
				payload = make(map[string]interface{})
				for key, values := range req.MultipartForm.Value {
					if len(values) > 0 {
						payload[key] = values[0]
					}
				}
				metaData, _ = json.Marshal(payload)
			}
		}

		// Extract key fields
		//createdBy := getStringField(payload, "created_by", "uploaded_by")
		//userRole := getStringField(payload, "user_role")
		//entityID := getStringField(payload, "user_id", "entity_id")
		//entityType := getStringField(payload, "entity_type")

		// Process next handler
		c.Next()

		// Capture status after processing
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()

		// Save audit asynchronously
		go func() {
			audit := models.AuditLog{
				EntityType:   strings.TrimPrefix(c.FullPath(), "/api/v1"),
				EntityID:     uuid.NewString(),
				Endpoint:     c.FullPath(),
				Actor:        userInfo.UserName,
				UserRole:     userInfo.UserRole,
				IPAddress:    clientIP,
				Payload:      metaData,
				ResponseCode: statusCode,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}

			if err := database.DB.Table(constants.AuditLogsTable).Create(&audit).Error; err != nil {
				logger.Error("Audit DB insert failed", zap.Error(err))
			}
		}()
	}
}

func getStringField(payload map[string]interface{}, fields ...string) string {
	for _, f := range fields {
		if val, ok := payload[f]; ok {
			if s, ok := val.(string); ok {
				return s
			}
		}
	}
	return ""
}
