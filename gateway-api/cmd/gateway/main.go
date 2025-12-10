package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/database"
	"github.com/yourcompany/agentic-gateway/internal/parser"
	"github.com/yourcompany/agentic-gateway/internal/server"
	"github.com/yourcompany/agentic-gateway/internal/services"
	"github.com/yourcompany/agentic-gateway/pkg/config"
	"github.com/yourcompany/agentic-gateway/pkg/opa"
	"github.com/yourcompany/agentic-gateway/pkg/utils"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	utils.InitGlobalLogger(cfg.Logging.Level, cfg.Logging.Format, cfg.Logging.Output)
	logger := utils.GetLogger()

	logger.Info("Starting Agentic Gateway...")
	logger.Info("Configuration loaded", "environment", "production")

	// Initialize database connections
	db, err := database.NewMySQLConnection(
		cfg.Database.MySQL.Host,
		cfg.Database.MySQL.Username,
		cfg.Database.MySQL.Password,
		cfg.Database.MySQL.Database,
		cfg.Database.MySQL.MaxOpenConns,
		cfg.Database.MySQL.MaxIdleConns,
		cfg.Database.MySQL.ConnMaxLifetime,
	)
	if err != nil {
		logger.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()

	logger.Info("Database connection established")

	// Initialize Redis
	redisClient, err := database.NewRedisConnection(
		cfg.Database.Redis.Host,
		cfg.Database.Redis.Password,
		cfg.Database.Redis.DB,
		cfg.Database.Redis.PoolSize,
	)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", "error", err)
	}
	defer redisClient.Close()

	logger.Info("Redis connection established")

	// Initialize OPA client
	opaClient := opa.NewClient(cfg.OPA.URL)

	// Initialize services
	queryService := services.NewQueryService(db)
	cacheService := services.NewCacheService(redisClient)
	auditService := services.NewAuditService()
	parser := parser.NewIntentParser()
	policyService := services.NewPolicyService(opaClient)
	intentService := services.NewIntentService(parser, queryService, cacheService, auditService, policyService)

	// Create HTTP server
	srv := server.NewServer(cfg, intentService, queryService, auditService, policyService)

	// Start server in goroutine
	go func() {
		logger.Info("Starting HTTP server", "port", cfg.Server.Port)
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", "error", err)
	}

	logger.Info("Server exited gracefully")
}

func Execute() error {
	main()
	return nil
}
