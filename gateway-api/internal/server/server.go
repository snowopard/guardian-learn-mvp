package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"github.com/yourcompany/agentic-gateway/internal/auth"
	"github.com/yourcompany/agentic-gateway/pkg/config"
	"github.com/yourcompany/agentic-gateway/pkg/utils"
)

type Server struct {
	router     *mux.Router
	httpServer *http.Server
	logger     zerolog.Logger
	config     *config.Config
	services   *ServiceContainer
}

func NewServer(cfg *config.Config, services *ServiceContainer) *Server {
	router := mux.NewRouter()

	// Initialize logger
	logger := utils.GetLogger()

	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	srv := &Server{
		router:     router,
		httpServer: server,
		logger:     logger,
		config:     cfg,
		services:   services,
	}

	srv.setupRoutes()
	srv.setupMiddleware()

	return srv
}

func (s *Server) setupRoutes() {
	// Public routes
	s.router.HandleFunc("/health", s.services.HealthHandler.HealthCheck).Methods("GET")
	s.router.HandleFunc("/ready", s.services.HealthHandler.ReadyCheck).Methods("GET")
	s.router.HandleFunc("/metrics", s.services.HealthHandler.Metrics).Methods("GET")

	// API routes
	api := s.router.PathPrefix("/api/v1").Subrouter()

	// Intent routes
	api.HandleFunc("/intent", s.services.IntentHandler.HandleIntent).Methods("POST")
	api.HandleFunc("/intent/{id}", s.services.IntentHandler.GetIntentStatus).Methods("GET")

	// Audit routes
	api.HandleFunc("/audit", s.services.AuditHandler.ListAuditEvents).Methods("GET")
	api.HandleFunc("/audit/{id}", s.services.AuditHandler.GetAuditEvent).Methods("GET")

	// Policy routes
	api.HandleFunc("/policies", s.services.PolicyHandler.ListPolicies).Methods("GET")
	api.HandleFunc("/policies/{id}", s.services.PolicyHandler.GetPolicy).Methods("GET")
	api.HandleFunc("/policies", s.services.PolicyHandler.CreatePolicy).Methods("POST")
	api.HandleFunc("/policies/{id}", s.services.PolicyHandler.UpdatePolicy).Methods("PUT")
	api.HandleFunc("/policies/{id}", s.services.PolicyHandler.DeletePolicy).Methods("DELETE")

	// Query routes
	api.HandleFunc("/query", s.services.QueryHandler.ExecuteQuery).Methods("POST")
	api.HandleFunc("/query/cache", s.services.QueryHandler.ClearCache).Methods("POST")

	// Authentication routes
	api.HandleFunc("/auth/login", s.services.AuthHandler.Login).Methods("POST")
	api.HandleFunc("/auth/refresh", s.services.AuthHandler.RefreshToken).Methods("POST")
	api.HandleFunc("/auth/logout", s.services.AuthHandler.Logout).Methods("POST")

	// WebSocket
	s.router.HandleFunc("/ws", s.services.WebSocketHandler.HandleWebSocket)

	// Serve static files for dashboard
	s.router.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))
}

func (s *Server) setupMiddleware() {
	// Global middleware
	s.router.Use(s.loggingMiddleware)
	s.router.Use(s.corsMiddleware)
	s.router.Use(s.securityHeadersMiddleware)

	// API-specific middleware
	api := s.router.PathPrefix("/api/v1").Subrouter()
	api.Use(s.authMiddleware)
	api.Use(s.rateLimitMiddleware)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create response wrapper
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Process request
		next.ServeHTTP(rw, r)

		// Log request
		duration := time.Since(start)
		s.logger.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("ip", getClientIP(r)).
			Int("status", rw.statusCode).
			Dur("duration", duration).
			Msg("HTTP request")
	})
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for public endpoints
		if r.URL.Path == "/api/v1/auth/login" ||
			r.URL.Path == "/api/v1/auth/refresh" ||
			r.URL.Path == "/health" ||
			r.URL.Path == "/ready" ||
			r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}

		// Validate token
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Extract token
		tokenString := ""
		parts := []string{}
		if strings.Contains(authHeader, " ") {
			parts = strings.Split(authHeader, " ")
		}

		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			tokenString = parts[1]
		} else {
			tokenString = authHeader
		}

		// Validate token
		authService := auth.NewAuthService(s.config.Security.JWTSecret)
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "user_role", claims.Role)
		ctx = context.WithValue(ctx, "tenant_id", claims.TenantID)
		ctx = context.WithValue(ctx, "user_claims", claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simple rate limiting - TODO: Implement proper rate limiting
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Start() error {
	s.logger.Info().Msgf("Starting server on %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info().Msg("Shutting down server...")
	return s.httpServer.Shutdown(ctx)
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func getClientIP(r *http.Request) string {
	// Get IP from X-Forwarded-For header
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	// Fall back to remote address
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}
