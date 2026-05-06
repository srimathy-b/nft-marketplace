package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand"
	"net/http"
	"nft-marketplace/config"
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/logger"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"gorm.io/gorm"
)

// ResponseBody - represents response entity
type ResponseBody struct {
	Status  string      `json:"Status"`
	Code    int         `json:"Code"`
	Message string      `json:"Message"`
	Data    interface{} `json:"Data"`
}

// ErrorResponseBody - represents error response entity
type ErrorResponseBody struct {
	Status  string `json:"Status"`
	Code    int    `json:"Code"`
	Message string `json:"Message"`
}

func Paginate(page int, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		//page, _ := strconv.Atoi(r.FormValue("page"))
		if page == 0 {
			page = constants.MinPageCount
		}
		//pageSize, _ := strconv.Atoi(r.FormValue("page_size"))
		switch {
		case pageSize > 100:
			pageSize = constants.MaxPageCount
		case pageSize <= 0:
			pageSize = constants.PageSize
		}
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

// InjectAuditFields injects audit info into the request body JSON
func InjectAuditFields(c *gin.Context, userID, userName, userRole, entityType string) error {
	// --- Step 1: Read original JSON body ---
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	c.Request.Body.Close()

	// --- Step 2: Unmarshal into a map ---
	payload := make(map[string]interface{})
	if len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, &payload); err != nil {
			return err
		}
	}

	// --- Step 3: Inject audit fields ---
	payload["created_by"] = userName
	payload["user_role"] = userRole
	payload["entity_type"] = entityType
	payload["entity_id"] = userID

	// --- Step 4: Marshal back and replace request body ---
	newBody, _ := json.Marshal(payload)
	c.Request.Body = io.NopCloser(bytes.NewBuffer(newBody))
	return nil
}

func GenerateUniqueCodeNumber() string {
	now := time.Now()
	random := randSeq(4) // e.g., "ABX3"
	return fmt.Sprintf("CODE-%s-%s", now.Format("20060102-150405"), random)
}

func randSeq(n int) string {
	letters := []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
func ContainsIgnoreCase(roles []string, target string) bool {
	target = strings.ToLower(target)
	for _, r := range roles {
		if strings.ToLower(r) == target {
			return true
		}
	}
	return false
}

// HashPhoneNumberFNV64 hashes a phone number string using FNV-1a 64-bit
func HashPhoneNumberFNV64(phoneNumber string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(phoneNumber))
	return h.Sum64()
}

func GenerateNextDisputeID(lastID string) string {
	const prefix = "D"
	const padLength = 4

	if lastID == "" {
		return fmt.Sprintf("%s%0*d", prefix, padLength, 1) // D0001
	}

	numPart := strings.TrimPrefix(lastID, prefix)
	num, err := strconv.Atoi(numPart)
	if err != nil || num < 0 {
		return fmt.Sprintf("%s%0*d", prefix, padLength, 1)
	}

	return fmt.Sprintf("%s%0*d", prefix, padLength, num+1)
}

type APICallParams struct {
	Method  string
	URL     string
	Body    interface{}
	Headers map[string]string
	Timeout time.Duration
}

func MakeAPICall(ctx context.Context, params APICallParams) ([]byte, int, error) {
	reqBody, err := json.Marshal(params.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
	}

	var mStart, mEnd runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	httpReq, err := http.NewRequestWithContext(ctx, params.Method, params.URL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, 0, fmt.Errorf("creating request failed: %w", err)
	}

	for k, v := range params.Headers {
		httpReq.Header.Set(k, v)
	}

	client := &http.Client{
		Timeout: params.Timeout,
	}

	respStart := time.Now()
	resp, err := client.Do(httpReq)
	respDuration := time.Since(respStart)
	if err != nil {
		return nil, 0, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	totalDuration := time.Since(startTime)
	respSize := len(body)

	runtime.ReadMemStats(&mEnd)
	memUsed := int64(mEnd.Alloc) - int64(mStart.Alloc)

	logger.Info("API Call Metrics",
		zap.String("url", params.URL),
		zap.String("method", params.Method),
		zap.Int("status_code", resp.StatusCode),
		zap.Duration("response_time", respDuration),
		zap.Duration("total_time", totalDuration),
		zap.Int("response_size_bytes", respSize),
		zap.Int64("memory_used_bytes", memUsed),
	)

	return body, resp.StatusCode, nil
}

// ValidateReconJWTConfig - helper
func ValidateReconJWTConfig(cfg config.JWTConfig) error {
	if cfg.Secret == "" {
		return fmt.Errorf("jwt secret cannot be empty")
	}
	if cfg.Issuer == "" {
		return fmt.Errorf("jwt issuer cannot be empty")
	}
	if cfg.Source == "" {
		return fmt.Errorf("jwt source cannot be empty")
	}
	if cfg.TokenType == "" {
		return fmt.Errorf("jwt token_type cannot be empty")
	}
	return nil
}
