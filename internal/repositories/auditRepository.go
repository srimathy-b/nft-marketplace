package repositories

import (
	"context"
	"go.uber.org/zap"
	"nft-marketplace/internal/db"
	"nft-marketplace/internal/models"
	"nft-marketplace/pkg/logger"
)

type AuditRepository struct {
	db *db.Database
}

func NewAuditRepository(db *db.Database) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) ListAuditLogs(ctx context.Context, req models.AuditQueryRequest) ([]models.AuditLog, int64, error) {
	logger.Info("AuditRepository: ListAuditLogs started", zap.Any("req", req))
	defer logger.Info("AuditRepository: ListAuditLogs ended")

	dbQuery := r.db.DB.WithContext(ctx).Model(&models.AuditLog{})

	if req.EntityType != "" {
		dbQuery = dbQuery.Where("entity_type = ?", req.EntityType)
	}
	if req.EntityID != "" {
		dbQuery = dbQuery.Where("entity_id = ?", req.EntityID)
	}
	if req.FromDate != "" {
		dbQuery = dbQuery.Where("created_at >= ?", req.FromDate)
	}
	if req.ToDate != "" {
		dbQuery = dbQuery.Where("created_at <= ?", req.ToDate)
	}

	// Total count
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		logger.Error("AuditRepository: count failed", zap.Error(err))
		return nil, 0, err
	}

	// Pagination
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	var logs []models.AuditLog
	if err := dbQuery.
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&logs).Error; err != nil {
		logger.Error("AuditRepository: fetch failed", zap.Error(err))
		return nil, 0, err
	}

	logger.Info("AuditRepository: audit logs fetched",
		zap.Int("count", len(logs)),
		zap.Int64("total", total),
	)
	return logs, total, nil
}
