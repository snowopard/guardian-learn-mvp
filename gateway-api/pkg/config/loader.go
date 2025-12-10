package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	defaultConfigPath = "config.yaml"
	envPrefix         = "AGENTIC_"
)

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	// Determine config file path
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = defaultConfigPath
	}

	// Load base config from file
	cfg, err := loadFromFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config from file: %w", err)
	}

	// Override with environment variables
	overrideFromEnv(cfg)

	// Set defaults for any missing values
	setDefaults(cfg)

	// Validate configuration
	if err := validateConfig(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

func loadFromFile(path string) (*Config, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func overrideFromEnv(cfg *Config) {
	// Server configuration
	if v := os.Getenv(envPrefix + "SERVER_PORT"); v != "" {
		cfg.Server.Port = parseInt(v, cfg.Server.Port)
	}
	if v := os.Getenv(envPrefix + "SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv(envPrefix + "SERVER_READ_TIMEOUT"); v != "" {
		cfg.Server.ReadTimeout = parseDuration(v, cfg.Server.ReadTimeout)
	}
	if v := os.Getenv(envPrefix + "SERVER_WRITE_TIMEOUT"); v != "" {
		cfg.Server.WriteTimeout = parseDuration(v, cfg.Server.WriteTimeout)
	}
	if v := os.Getenv(envPrefix + "SERVER_IDLE_TIMEOUT"); v != "" {
		cfg.Server.IdleTimeout = parseDuration(v, cfg.Server.IdleTimeout)
	}

	// Database configuration
	if v := os.Getenv(envPrefix + "DB_HOST"); v != "" {
		cfg.Database.MySQL.Host = v
	}
	if v := os.Getenv(envPrefix + "DB_USERNAME"); v != "" {
		cfg.Database.MySQL.Username = v
	}
	if v := os.Getenv(envPrefix + "DB_PASSWORD"); v != "" {
		cfg.Database.MySQL.Password = v
	}
	if v := os.Getenv(envPrefix + "DB_DATABASE"); v != "" {
		cfg.Database.MySQL.Database = v
	}
	if v := os.Getenv(envPrefix + "DB_MAX_OPEN_CONNS"); v != "" {
		cfg.Database.MySQL.MaxOpenConns = parseInt(v, cfg.Database.MySQL.MaxOpenConns)
	}
	if v := os.Getenv(envPrefix + "DB_MAX_IDLE_CONNS"); v != "" {
		cfg.Database.MySQL.MaxIdleConns = parseInt(v, cfg.Database.MySQL.MaxIdleConns)
	}
	if v := os.Getenv(envPrefix + "DB_CONN_MAX_LIFETIME"); v != "" {
		cfg.Database.MySQL.ConnMaxLifetime = parseDuration(v, cfg.Database.MySQL.ConnMaxLifetime)
	}

	// Redis configuration
	if v := os.Getenv(envPrefix + "REDIS_HOST"); v != "" {
		cfg.Database.Redis.Host = v
	}
	if v := os.Getenv(envPrefix + "REDIS_PASSWORD"); v != "" {
		cfg.Database.Redis.Password = v
	}
	if v := os.Getenv(envPrefix + "REDIS_DB"); v != "" {
		cfg.Database.Redis.DB = parseInt(v, cfg.Database.Redis.DB)
	}
	if v := os.Getenv(envPrefix + "REDIS_POOL_SIZE"); v != "" {
		cfg.Database.Redis.PoolSize = parseInt(v, cfg.Database.Redis.PoolSize)
	}

	// Security configuration
	if v := os.Getenv(envPrefix + "JWT_SECRET"); v != "" {
		cfg.Security.JWTSecret = v
	}
	if v := os.Getenv(envPrefix + "TOKEN_EXPIRY"); v != "" {
		cfg.Security.TokenExpiry = v
	}
	if v := os.Getenv(envPrefix + "CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.Security.CorsAllowedOrigins = strings.Split(v, ",")
	}

	// OPA configuration
	if v := os.Getenv(envPrefix + "OPA_URL"); v != "" {
		cfg.OPA.URL = v
	}
	if v := os.Getenv(envPrefix + "OPA_TIMEOUT"); v != "" {
		cfg.OPA.Timeout = parseDuration(v, cfg.OPA.Timeout)
	}

	// Logging configuration
	if v := os.Getenv(envPrefix + "LOG_LEVEL"); v != "" {
		cfg.Logging.Level = v
	}
	if v := os.Getenv(envPrefix + "LOG_FORMAT"); v != "" {
		cfg.Logging.Format = v
	}
	if v := os.Getenv(envPrefix + "LOG_OUTPUT"); v != "" {
		cfg.Logging.Output = v
	}
}

func setDefaults(cfg *Config) {
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.Server.ReadTimeout == 0 {
		cfg.Server.ReadTimeout = 10 * time.Second
	}
	if cfg.Server.WriteTimeout == 0 {
		cfg.Server.WriteTimeout = 30 * time.Second
	}
	if cfg.Server.IdleTimeout == 0 {
		cfg.Server.IdleTimeout = 120 * time.Second
	}

	if cfg.Database.MySQL.MaxOpenConns == 0 {
		cfg.Database.MySQL.MaxOpenConns = 25
	}
	if cfg.Database.MySQL.MaxIdleConns == 0 {
		cfg.Database.MySQL.MaxIdleConns = 5
	}
	if cfg.Database.MySQL.ConnMaxLifetime == 0 {
		cfg.Database.MySQL.ConnMaxLifetime = 5 * time.Minute
	}

	if cfg.Database.Redis.PoolSize == 0 {
		cfg.Database.Redis.PoolSize = 10
	}

	if cfg.Security.JWTSecret == "" {
		cfg.Security.JWTSecret = "default-secret-change-in-production"
	}
	if cfg.Security.TokenExpiry == "" {
		cfg.Security.TokenExpiry = "24h"
	}

	if cfg.OPA.Timeout == 0 {
		cfg.OPA.Timeout = 5 * time.Second
	}

	if cfg.Logging.Level == "" {
		cfg.Logging.Level = "info"
	}
	if cfg.Logging.Format == "" {
		cfg.Logging.Format = "json"
	}
	if cfg.Logging.Output == "" {
		cfg.Logging.Output = "stdout"
	}

	if cfg.Metrics.Port == 0 {
		cfg.Metrics.Port = 9090
	}
	if cfg.Metrics.Path == "" {
		cfg.Metrics.Path = "/metrics"
	}

	if cfg.Cache.TTL == 0 {
		cfg.Cache.TTL = 5 * time.Minute
	}
	if cfg.Cache.MaxSize == 0 {
		cfg.Cache.MaxSize = 10000
	}

	if cfg.RateLimit.RequestsPerSecond == 0 {
		cfg.RateLimit.RequestsPerSecond = 100
	}
	if cfg.RateLimit.BurstSize == 0 {
		cfg.RateLimit.BurstSize = 500
	}
}

func validateConfig(cfg *Config) error {
	// Validate server configuration
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", cfg.Server.Port)
	}

	// Validate database configuration
	if cfg.Database.MySQL.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if cfg.Database.MySQL.Username == "" {
		return fmt.Errorf("database username is required")
	}

	// Validate security configuration
	if cfg.Security.JWTSecret == "default-secret-change-in-production" {
		return fmt.Errorf("JWT secret must be changed from default in production")
	}

	return nil
}

func parseInt(s string, defaultValue int) int {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	if err != nil {
		return defaultValue
	}
	return result
}

func parseDuration(s string, defaultValue time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return defaultValue
	}
	return d
}
