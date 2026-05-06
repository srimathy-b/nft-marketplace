package services

import (
	"context"
	"errors"
	"nft-marketplace/internal/models"
	"nft-marketplace/internal/repositories"
	"nft-marketplace/pkg/logger"

	"go.uber.org/zap"

	"github.com/google/uuid"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, user *models.Operator) error {
	logger.Info("Service: CreateUser started")
	defer logger.Info("Service: CreateUser ended")

	return s.repo.CreateUser(ctx, user)
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (models.Operator, error) {
	logger.Info("GetUserByID service started", zap.String("user_id", id))
	defer logger.Info("GetUserByID service ended")

	if id == "" {
		return models.Operator{}, errors.New("user_id cannot be empty")
	}

	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("failed to fetch user by id", zap.String("user_id", id), zap.Error(err))
		return models.Operator{}, err
	}
	return user, nil
}

func (s *UserService) UpdateUserRoles(ctx context.Context, userID uuid.UUID, roles models.UserUpdateRequest) error {
	logger.Info("Service: UpdateUserRoles started")
	defer logger.Info("Service: UpdateUserRoles ended")

	return s.repo.UpdateUserRoles(ctx, userID, roles)
}

func (s *UserService) SoftDeleteUser(ctx context.Context, userID uuid.UUID) error {
	logger.Info("Service: SoftDeleteUser started")
	defer logger.Info("Service: SoftDeleteUser ended")

	return s.repo.SoftDeleteUser(ctx, userID)
}

func (s *UserService) ListUsers(
	ctx context.Context,
	req models.GenericQueryRequest,
) (*models.PaginationResponse, error) {

	logger.Info("UserService: ListUsers started", zap.Any("req", req))
	defer logger.Info("UserService: ListUsers ended")

	users, totalCount, err := s.repo.ListUsers(ctx, req)
	if err != nil {
		logger.Error("UserService: repository error", zap.Error(err))
		return nil, err
	}

	return &models.PaginationResponse{
		Items:      users,
		TotalCount: totalCount,
		Page:       req.PageReq.Page,
		PageSize:   req.PageReq.PageSize,
	}, nil
}
