package services

import (
	"context"
	"go.uber.org/zap"
	"nft-marketplace/internal/models"
	"nft-marketplace/internal/repositories"
	"nft-marketplace/pkg/logger"
)

type AuditService struct {
	repo *repositories.AuditRepository
}

func NewAuditService(repo *repositories.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) ListAuditLogs(ctx context.Context, req models.AuditQueryRequest) (*models.PaginationResponse, error) {
	logger.Info("AuditService: ListAuditLogs started", zap.Any("req", req))
	defer logger.Info("AuditService: ListAuditLogs ended")

	logs, total, err := s.repo.ListAuditLogs(ctx, req)
	if err != nil {
		logger.Error("AuditService: failed to list audit logs", zap.Error(err))
		return nil, err
	}

	return &models.PaginationResponse{
		Items:      logs,
		TotalCount: total,
		Page:       req.Page,
		PageSize:   req.PageSize,
	}, nil
}
