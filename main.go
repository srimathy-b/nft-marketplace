package main

import (
	"fmt"
	"nft-marketplace/api/handlers"
	"nft-marketplace/api/middleware"
	"nft-marketplace/api/validator"
	"nft-marketplace/config"
	"nft-marketplace/docs"
	"nft-marketplace/internal/db"
	"nft-marketplace/pkg/logger"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title Telco Backend
// @version 1.0
// @description API for telco backend system
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath /api/v1/
// @schemes  http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	configFilePath := os.Getenv("CONFIG_FILE_PATH")
	if configFilePath == "" {
		configFilePath = "config/config.yaml"
	}

	// Load configuration
	cfg, err := config.Load(configFilePath)
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(cfg.Logger.Level); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = logger.Sync() }()

	logger.Info("Starting nft-marketplace service")

	// Initialize Sentry
	//if err := sentry.Init(sentry.ClientOptions{
	//	Dsn:              cfg.Sentry.DNS,
	//	Environment:      cfg.Sentry.Environment,
	//	Release:          cfg.Sentry.Release,
	//	EnableTracing:    cfg.Sentry.EnableTracing,
	//	AttachStacktrace: cfg.Sentry.AttachStacktrace,
	//	TracesSampleRate: cfg.Sentry.TracesSampleRate,
	//	Debug:            cfg.Sentry.Debug,
	//	SendDefaultPII:   cfg.Sentry.SendDefaultPII,
	//	BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
	//		if hint.Context != nil {
	//			if req, ok := hint.Context.Value(sentry.RequestContextKey).(*http.Request); ok {
	//				event.Request = sentry.NewRequest(req)
	//			}
	//		}
	//		return event
	//	},
	//}); err != nil {
	//	fmt.Printf("Sentry initialization failed: %v\n", err)
	//}
	//defer sentry.Flush(2 * time.Second)

	// Initialize Gin
	r := gin.New()
	r.Use(gin.Recovery())

	// Apply global middlewares
	//r.Use(middleware.Logger())       // 🔹 You'll need to adapt your logger middleware to Gin
	r.Use(middleware.CORS()) // 🔹 Adapt your CORS middleware to Gin
	//r.Use(middleware.RateLimit(cfg)) // 🔹 Replace Echo rate limiter with Gin-compatible one
	// Register validators
	validator.RegisterValidators()

	// Connect database
	database, err := db.New(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer func() { _ = database.Close() }()

	if cfg.InitDBSchema {
		if cfg.InitDBScriptPath != "" {
			if err := database.InitializeDBSchemas(cfg.InitDBScriptPath); err != nil {
				logger.Fatal("Schema initialization failed", zap.Error(err))
			}
		}
	}
	//r.Use(middleware.AuditMiddleware(database))

	// Swagger docs
	docs.SwaggerInfo.Host = cfg.Server.Host
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Setup routes
	handlers.SetupRoutes(r, cfg, database)

	// Start server
	address := fmt.Sprintf(":%d", cfg.Server.Port)
	//address := fmt.Sprintf(":%s", strings.Split(cfg.Server.Host, ":")[1])
	if err := r.Run(address); err != nil {
		logger.Error("Error while running the server", zap.Error(err))
	}
}
