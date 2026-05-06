package services

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
	"nft-marketplace/internal/models"
	"nft-marketplace/internal/repositories"
	"nft-marketplace/pkg/logger"
	"nft-marketplace/pkg/utils"
	"reflect"
	"testing"
	"time"
)

func TestNewRoleService(t *testing.T) {
	type args struct {
		repo *repositories.RoleRepository
	}
	tests := []struct {
		name string
		args args
		want *RoleService
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewRoleService(tt.args.repo); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewRoleService() = %v, want %v", got, tt.want)
			}
		})
	}
}

// NewRoleRepositoryWithDB is a helper to create a RoleRepository with a custom DB (for tests)
func NewRoleRepositoryWithDB(db *gorm.DB) *repositories.RoleRepository {
	return &repositories.RoleRepository{DB: db}
}

func TestRoleService_CreateRole(t *testing.T) {
	db := utils.ConfigMock(t)
	if db == nil {
		logger.Error("Failed to initialize mock database")
	}
	repo := repositories.NewRoleRepository(db)
	svc := NewRoleService(repo)
	type fields struct {
		repo *repositories.RoleRepository
	}
	type args struct {
		role *models.Role
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			name:    "valid role",
			fields:  fields{repo: repo},
			args:    args{role: &models.Role{Name: "Admin", Description: "Administrator"}},
			wantErr: false,
		},
		{
			name:    "empty name",
			fields:  fields{repo: repo},
			args:    args{role: &models.Role{Name: "", Description: "No name"}},
			wantErr: false, // service does not validate name
		},
		{
			name:    "duplicate role",
			fields:  fields{repo: repo},
			args:    args{role: &models.Role{Name: "Admin", Description: "Duplicate"}},
			wantErr: true,
		},
		{
			name:    "nil role",
			fields:  fields{repo: repo},
			args:    args{role: nil},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &RoleService{
				repo: tt.fields.repo,
			}
			tx := db.DB.Begin()
			defer tx.Rollback()
			tempRepo := NewRoleRepositoryWithDB(tx)
			svc.repo = tempRepo

			err := svc.CreateRole(tt.args.role)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				dbRole, err := tempRepo.GetByID(tt.args.role.RoleID.String())
				assert.NoError(t, err)
				assert.Equal(t, tt.args.role.Name, dbRole.Name)
				assert.Equal(t, tt.args.role.Description, dbRole.Description)
				assert.NotZero(t, dbRole.RoleID)
				assert.WithinDuration(t, dbRole.CreatedAt, dbRole.UpdatedAt, time.Second)
			}
		})
	}
}

func TestRoleService_DeleteRole(t *testing.T) {
	type fields struct {
		repo *repositories.RoleRepository
	}
	type args struct {
		id string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &RoleService{
				repo: tt.fields.repo,
			}
			if err := s.DeleteRole(tt.args.id); (err != nil) != tt.wantErr {
				t.Errorf("DeleteRole() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRoleService_GetRole(t *testing.T) {
	type fields struct {
		repo *repositories.RoleRepository
	}
	type args struct {
		id string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *models.Role
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &RoleService{
				repo: tt.fields.repo,
			}
			got, err := s.GetRole(tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetRole() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetRole() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRoleService_ListRoles(t *testing.T) {
	type fields struct {
		repo *repositories.RoleRepository
	}
	type args struct {
		ctx context.Context
		req models.GenericQueryRequest
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *models.PaginationResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &RoleService{
				repo: tt.fields.repo,
			}
			got, err := s.ListRoles(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("ListRoles() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ListRoles() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRoleService_UpdateRole(t *testing.T) {
	type fields struct {
		repo *repositories.RoleRepository
	}
	type args struct {
		role *models.Role
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &RoleService{
				repo: tt.fields.repo,
			}
			if err := s.UpdateRole(tt.args.role); (err != nil) != tt.wantErr {
				t.Errorf("UpdateRole() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
