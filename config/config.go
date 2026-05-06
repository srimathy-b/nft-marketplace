package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// Config represents the main configuration structure
type Config struct {
	Server           ServerConfig         `mapstructure:"server"`
	Database         DatabaseConfig       `mapstructure:"database"`
	IJDatabase       DatabaseConfig       `mapstructure:"ijDatabase"`
	Logger           LoggerConfig         `mapstructure:"logger"`
	Sentry           SentryConfig         `mapstructure:"sentry"`
	RateLimitConfig  RateLimitConfig      `mapstructure:"rateLimit"`
	PrometheusConfig PrometheusConfig     `mapstructure:"prometheusConfig"`
	InitDBSchema     bool                 `mapstructure:"initDBSchema"`
	InitDBScriptPath string               `mapstructure:"initDBScriptPath"`
	Auth0Credentials Auth0Credentials     `mapstructure:"auth0Credentials"`
	MailCredentials  MailCredentials      `mapstructure:"mailCredentials"`
	Services         Services             `mapstructure:"services"`
	BatchScheduler   BatchSchedulerConfig `mapstructure:"batch_scheduler"`
	JWT              JWTConfig            `mapstructure:"jwt"`
}

type BatchSchedulerConfig struct {
	Time     int    `mapstructure:"time"`
	Timezone string `mapstructure:"timezone"`
}
type Services struct {
	Injector       Service `mapstructure:"injector"`
	Reconciliation Service `mapstructure:"reconciliation"`
}
type Service struct {
	BaseUrl string `mapstructure:"base_url"`
}

// PrometheusConfig - Prometheus
type PrometheusConfig struct {
	MetricsPort string `mapstructure:"metricsPort"`
}

// RateLimitConfig - rate
type RateLimitConfig struct {
	Requests float64       `yaml:"requests"`
	Duration time.Duration `yaml:"duration"` // This will automatically parse strings like "1m"
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	User           string `mapstructure:"user"`
	Password       string `mapstructure:"password"`
	DBName         string `mapstructure:"dbname"`
	InjectorDBName string `mapstructure:"injectorDBName"`
	SSLMode        string `mapstructure:"sslmode"`
}

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level string `mapstructure:"level"`
}

// SentryConfig holds Sentry configuration
type SentryConfig struct {
	DNS              string  `mapstructure:"dsn"`
	Environment      string  `mapstructure:"environment"`
	Release          string  `mapstructure:"release"`
	EnableTracing    bool    `mapstructure:"enableTracing"`
	AttachStacktrace bool    `mapstructure:"attachStacktrace"`
	TracesSampleRate float64 `mapstructure:"tracesSampleRate"`
	Debug            bool    `mapstructure:"debug"`
	SendDefaultPII   bool    `mapstructure:"sendDefaultPii"`
}

// Auth0Credentials - auth0 configuration
type Auth0Credentials struct {
	Domain   string `mapstructure:"domain"`
	Audience string `mapstructure:"audience"`
}

// MailCredentials - entity
type MailCredentials struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Sender   string `mapstructure:"sender"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
	BaseUrl  string `mapstructure:"base_url"`
}

// JWTConfig - jwt
type JWTConfig struct {
	Secret    string `mapstructure:"secret"`
	Issuer    string `mapstructure:"issuer"`
	Source    string `mapstructure:"source"`
	TokenType string `mapstructure:"token_type"`
}

// AppConfig is the global configuration instance
var AppConfig *Config

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	config := &Config{}
	AppConfig = config // store globally

	// Set defaults
	viper.SetDefault("server.port", 2597)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("logger.level", "info")

	// Set config name and path
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	if configPath == "" {
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
	} else {
		viper.AddConfigPath(filepath.Dir(configPath))
		viper.SetConfigName(filepath.Base(configPath))
	}

	// Enable environment variables override
	viper.AutomaticEnv()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Unmarshal config into struct
	if err := viper.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Override with environment variables if present
	if os.Getenv("DB_HOST") != "" {
		config.Database.Host = os.Getenv("DB_HOST")
	}
	if os.Getenv("DB_PORT") != "" {
		_, err := fmt.Sscanf(os.Getenv("DB_PORT"), "%d", &config.Database.Port)
		if err != nil {
			return nil, err
		}
	}
	if os.Getenv("DB_USER") != "" {
		config.Database.User = os.Getenv("DB_USER")
	}
	if os.Getenv("DB_PASSWORD") != "" {
		config.Database.Password = os.Getenv("DB_PASSWORD")
	}
	if os.Getenv("DB_NAME") != "" {
		config.Database.DBName = os.Getenv("DB_NAME")
	}
	if os.Getenv("SERVER_PORT") != "" {
		_, err := fmt.Sscanf(os.Getenv("SERVER_PORT"), "%d", &config.Server.Port)
		if err != nil {
			return nil, err
		}
	}

	return config, nil
}

// GetDSN returns the PostgreSQL connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}
