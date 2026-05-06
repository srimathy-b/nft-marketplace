package db

import (
	"context"
	"database/sql"
	"fmt"
	"nft-marketplace/config"
	"nft-marketplace/pkg/logger"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// Database represents a PostgreSQL database connection
type Database struct {
	DB         *gorm.DB
	InjectorDB *gorm.DB
}

// New initializes both TelcoDB and InjectorDB
func New(cfg *config.DatabaseConfig) (*Database, error) {
	db, err := newConnection(cfg, cfg.DBName)
	if err != nil {
		return nil, err
	}

	injectorDB, err := newConnection(cfg, cfg.InjectorDBName)
	if err != nil {
		return nil, err
	}

	return &Database{
		DB:         db,
		InjectorDB: injectorDB,
	}, nil
}

// newConnection creates and initializes a new Database instance with the provided configuration
func newConnection(cfg *config.DatabaseConfig, DBName string) (*gorm.DB, error) {
	connectionString := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, DBName, cfg.Port, cfg.SSLMode,
	)
	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open GORM DB: %w", err)
	}

	// Register Prometheus DB metrics
	//metrics.RegisterDBMetrics(db)

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB from gorm.DB: %w", err)
	}

	// Set connection pool parameters
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Check connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("Connected to PostgreSQL database",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.DBName))

	return db, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}
	logger.Info("Closing database connection")
	return sqlDB.Close()
}

// Ping checks if the database connection is still alive
func (d *Database) Ping(ctx context.Context) error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB for ping: %w", err)
	}
	return sqlDB.PingContext(ctx)
}

// Begin starts a new transaction
func (d *Database) Begin() *gorm.DB {
	return d.DB.Begin()
}

// BeginTx starts a new transaction with the provided context
func (d *Database) BeginTx(ctx context.Context, opts *sql.TxOptions) (*gorm.DB, error) {
	return d.DB.WithContext(ctx).Begin(opts), nil
}

// InitializeDBSchemas executes a SQL file to create/update database schemas
func (d *Database) InitializeDBSchemas(filePath string) error {
	logger.Info("<--- InitializeDBSchemas Starts --->")
	defer logger.Info("<--- InitializeDBSchemas Ends --->")

	// Read SQL file
	sqlFile, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read SQL file: %w", err)
	}

	// Execute SQL file with GORM's raw execution
	if err := d.DB.Exec(string(sqlFile)).Error; err != nil {
		return fmt.Errorf("failed to execute SQL script: %w", err)
	}

	logger.Info("SQL file executed successfully",
		zap.String("file", filePath))

	return nil
}
