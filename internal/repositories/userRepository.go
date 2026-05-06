package repositories

import (
	"context"
	"errors"
	"fmt"
	"nft-marketplace/internal/db"
	"nft-marketplace/internal/models"
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/logger"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db *db.Database
}

func NewUserRepository(db *db.Database) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *models.Operator) error {
	logger.Info("Repo: CreateUser started")
	defer logger.Info("Repo: CreateUser ended")

	tx := r.db.DB.WithContext(ctx).Begin()

	// Create roles and check special roles
	//for _, role := range user.Roles {
	//if role.Name == "analyst" || role.Name == "manager" {
	//op := models.Operator{OperatorID: uuid.New()}
	//if err := tx.Create(&op).Error; err != nil {
	//	tx.Rollback()
	//	return err
	//}
	//}
	//if role.Name == "partner" {
	//	p := models.Partner{PartnerID: uuid.New()}
	//	if err := tx.Create(&p).Error; err != nil {
	//		tx.Rollback()
	//		return err
	//	}
	//}
	//}

	//if err := tx.Create(user).Error; err != nil {
	//	tx.Rollback()
	//	return err
	//}
	rolesArray := pq.StringArray(user.Roles)
	var count int64
	if err := r.db.DB.WithContext(ctx).
		Model(&models.Role{}).
		Where("name = ANY(?)", rolesArray).
		Count(&count).Error; err != nil {
		logger.Error("UserRepository: failed to query roles - " + err.Error())
		return err
	}

	if count != int64(len(user.Roles)) {
		logger.Error("UserRepository: some roles are invalid")
		return errors.New("one or more roles are invalid")
	}

	if err := r.db.DB.Create(user).Error; err != nil {
		logger.Error("UserRepository: failed to create role: " + err.Error())
		return err
	}

	return tx.Commit().Error
}

// GetUserByID fetches by ID
func (r *UserRepository) GetUserByID(ctx context.Context, id string) (models.Operator, error) {
	logger.Info("ConfigRepository: GetUserByID started")
	defer logger.Info("ConfigRepository: GetUserByID ended")

	var user models.Operator
	err := r.db.DB.WithContext(ctx).
		Table(constants.OperatorTable).
		Where("operator_id = ?", id).
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn("UserRepository: user not found", zap.String("user_id", id))
		return models.Operator{}, gorm.ErrRecordNotFound
	} else if err != nil {
		logger.Error("UserRepository: failed to fetch user", zap.String("user_id", id), zap.Error(err))
		return models.Operator{}, err
	}
	logger.Info("user fetched by ID", zap.String("user_id", id))
	return user, nil
}

func (r *UserRepository) UpdateUserRoles(ctx context.Context, userID uuid.UUID, req models.UserUpdateRequest) error {
	logger.Info("Repo: UpdateUserRoles started")
	defer logger.Info("Repo: UpdateUserRoles ended")

	if len(req.Roles) == 0 {
		logger.Error("Repo: UpdateUserRoles failed - roles cannot be empty")
		return errors.New("roles cannot be empty")
	}

	var count int64
	if err := r.db.DB.WithContext(ctx).
		Model(&models.Role{}).
		Where("name IN ?", req.Roles).
		Count(&count).Error; err != nil {
		logger.Error("RoleRepository: failed to query roles - " + err.Error())
		return err
	}

	if count != int64(len(req.Roles)) {
		logger.Error("RoleRepository: some roles are invalid")
		return errors.New("one or more roles are invalid")
	}

	// Prepare update
	updateFields := map[string]interface{}{
		"roles": pq.StringArray(req.Roles),
	}

	if req.Status != "" {
		updateFields["status"] = req.Status
	}

	if req.Name != "" {
		updateFields["name"] = req.Name
	}

	// Execute update
	result := r.db.DB.WithContext(ctx).
		Model(&models.Operator{}).
		Where("operator_id = ?", userID).
		Updates(updateFields)

	if result.Error != nil {
		logger.Error("Repo: UpdateUserRoles failed - " + result.Error.Error())
		return fmt.Errorf("failed to update user roles: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		logger.Error("Repo: UpdateUserRoles failed - user not found")
		return errors.New("user not found")
	}
	return nil
}

func (r *UserRepository) SoftDeleteUser(ctx context.Context, userID uuid.UUID) error {
	logger.Info("Repo: SoftDeleteUser started")
	defer logger.Info("Repo: SoftDeleteUser ended")

	if err := r.db.DB.Delete(&models.Operator{}, "operator_id = ?", userID).Error; err != nil {
		logger.Error("RoleRepository: failed to delete role: " + err.Error())
		return err
	}
	return nil

}

func (r *UserRepository) ListUsers(
	ctx context.Context,
	req models.GenericQueryRequest,
) ([]models.Operator, int64, error) {

	logger.Info("UserRepository: ListUsers started", zap.Any("req", req))
	defer logger.Info("UserRepository: ListUsers ended")

	dbQuery := r.db.DB.WithContext(ctx).Model(&models.Operator{})

	// Optional search across name/email
	if req.PageReq.Search != "" {
		pattern := "%" + req.PageReq.Search + "%"
		dbQuery = dbQuery.Where("name ILIKE ? OR email ILIKE ?", pattern, pattern)
	}

	// Optional single key/value filter
	if req.PageReq.Filter.Key != "" && req.PageReq.Filter.Value != "" {
		dbQuery = dbQuery.Where(fmt.Sprintf("%s = ?", req.PageReq.Filter.Key), req.PageReq.Filter.Value)
	}

	// Optional multiple filters
	arrayColumns := map[string]bool{
		"roles": true,
	}

	for _, f := range req.PageReq.MultipleFilters {
		key := strings.TrimSpace(f.Key)
		value := strings.TrimSpace(f.Value)

		if key == "" || value == "" {
			continue
		}

		if arrayColumns[key] {
			// ARRAY CONTAINS check
			dbQuery = dbQuery.Where(fmt.Sprintf("%q @> ARRAY[?]", key), value)
		} else {
			// Normal text/number check
			dbQuery = dbQuery.Where(fmt.Sprintf("%q = ?", key), value)
		}
	}

	// Date range
	if req.PageReq.FromDate != "" {
		dbQuery = dbQuery.Where("updated_at >= ?", req.PageReq.FromDate)
	}
	if req.PageReq.ToDate != "" {
		dbQuery = dbQuery.Where("updated_at <= ?", req.PageReq.ToDate)
	}

	// Sorting
	sortField := req.PageReq.Sort.Key
	sortOrder := strings.ToUpper(req.PageReq.Sort.Value)
	if sortField == "" {
		sortField = "updated_at"
	}
	if sortOrder != "ASC" && sortOrder != "DESC" {
		sortOrder = "DESC"
	}
	dbQuery = dbQuery.Order(fmt.Sprintf("%s %s", sortField, sortOrder))

	// Total count before pagination
	var totalCount int64
	if err := dbQuery.Count(&totalCount).Error; err != nil {
		logger.Error("UserRepository: count failed", zap.Error(err))
		return nil, 0, err
	}

	// Pagination
	page := req.PageReq.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageReq.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	var users []models.Operator
	if err := dbQuery.Limit(pageSize).Offset(offset).Preload(clause.Associations).Find(&users).Error; err != nil {
		logger.Error("UserRepository: fetch failed", zap.Error(err))
		return nil, 0, err
	}

	logger.Info("UserRepository: users fetched",
		zap.Int("count", len(users)),
		zap.Int64("totalCount", totalCount),
	)

	return users, totalCount, nil
}
