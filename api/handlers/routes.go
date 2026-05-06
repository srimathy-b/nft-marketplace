package handlers

import (
	"fmt"
	"nft-marketplace/api/middleware"
	"nft-marketplace/config"
	"nft-marketplace/internal"
	"nft-marketplace/internal/db"
	"nft-marketplace/internal/repositories"
	"nft-marketplace/internal/services"
	"nft-marketplace/pkg/constants"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

func SetupRoutes(r *gin.Engine, cfg *config.Config, database *db.Database) {

	// new auth

	auth0Credentials := cfg.Auth0Credentials
	newAuth := middleware.NewAuth(auth0Credentials.Audience, auth0Credentials.Domain, database)

	userRepo := repositories.NewUserRepository(database)
	auditRepo := repositories.NewAuditRepository(database)

	userService := services.NewUserService(userRepo)
	auditService := services.NewAuditService(auditRepo)

	healthHandler := NewHealthHandler(database, cfg)
	userHandler := NewUserHandler(userService)
	auditHandler := NewAuditHandler(auditService)

	c := cron.New(cron.WithSeconds())
	spec := fmt.Sprintf("0 */%d * * * *", cfg.BatchScheduler.Time)
	c.AddFunc(spec, func() {
		fmt.Println("Start RunBatchJobCron at:", time.Now())
		internal.StartCronScheduler(cfg, batchesService)
	})
	//c.Start()

	// Public routes
	publicGroup := r.Group(constants.API)
	{
		publicGroup.GET("/health", healthHandler.HealthCheck)
		publicGroup.GET("/ready", healthHandler.ReadinessCheck)
	}

	v1 := r.Group(constants.API)

	// recon service calls
	recon := r.Group(constants.API + constants.Recon)
	recon.Use(newAuth.ReconAuthMiddleware(cfg.JWT))
	{
	}

	v1.Use(newAuth.JWTMiddleware(), newAuth.RoleMiddleware(constants.RoleAdmin, constants.RoleAnalyst, constants.RoleManager))
	{

		v1.POST(constants.CreateUserEndpoint, userHandler.CreateUser)
		v1.GET(constants.GetUserByIdEndpoint, userHandler.GetUserByID)
		v1.PATCH(constants.UpdateUserRolesEndpoint, userHandler.UpdateUserRoles)
		v1.DELETE(constants.DeleteUserEndpoint, userHandler.DeleteUser)
		v1.POST(constants.ListUsersEndpoint, userHandler.ListUsers)

		//audit
		v1.GET(constants.ListAuditLogsEndpoint, auditHandler.ListAuditLogs)

	}

	// Start scheduler every 10 minutes
	//go batchesHandler.StartBatchScheduler()
}
