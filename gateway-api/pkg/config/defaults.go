package config

import "time"

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         8080,
			Host:         "0.0.0.0",
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
		Database: DatabaseConfig{
			MySQL: MySQLConfig{
				Host:            "localhost:3306",
				Username:        "agentic_user",
				Password:        "",
				Database:        "agentic_gateway",
				MaxOpenConns:    25,
				MaxIdleConns:    5,
				ConnMaxLifetime: 5 * time.Minute,
			},
			Redis: RedisConfig{
				Host:     "localhost:6379",
				Password: "",
				DB:       0,
				PoolSize: 10,
			},
		},
		Security: SecurityConfig{
			JWTSecret:          "change-this-in-production",
			TokenExpiry:        "24h",
			CorsAllowedOrigins: []string{"http://localhost:3000"},
		},
		OPA: OPAConfig{
			URL:     "http://localhost:8181",
			Timeout: 5 * time.Second,
		},
		Kafka: KafkaConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "agentic-audit-logs",
			GroupID: "audit-consumer",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
		Metrics: MetricsConfig{
			Enabled: true,
			Port:    9090,
			Path:    "/metrics",
		},
		Cache: CacheConfig{
			Enabled: true,
			TTL:     5 * time.Minute,
			MaxSize: 10000,
		},
		RateLimit: RateLimitConfig{
			Enabled:           true,
			RequestsPerSecond: 100,
			BurstSize:         500,
		},
		Compliance: ComplianceConfig{
			HIPAA: HIPAAConfig{
				Enabled:       true,
				MaxPHIRecords: 1000,
			},
			GDPR: GDPRConfig{
				Enabled:           true,
				DataRetentionDays: 730,
			},
			PCIDSS: PCIDSSConfig{
				Enabled:         true,
				MaskCardNumbers: true,
			},
		},
	}
}
