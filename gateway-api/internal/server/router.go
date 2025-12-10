package server

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/yourcompany/agentic-gateway/internal/handlers"
	"github.com/yourcompany/agentic-gateway/internal/services"
	"github.com/yourcompany/agentic-gateway/pkg/opa"
)

func setupRoutes(router *mux.Router, services *ServiceContainer) {
	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Health endpoints (no auth required)
	router.HandleFunc("/health", services.HealthHandler.HealthCheck).Methods("GET")
	router.HandleFunc("/ready", services.HealthHandler.ReadyCheck).Methods("GET")
	router.HandleFunc("/metrics", services.HealthHandler.Metrics).Methods("GET")

	// Intent endpoints
	intentAPI := api.PathPrefix("/intent").Subrouter()
	intentAPI.Use(authMiddleware)
	intentAPI.HandleFunc("", services.IntentHandler.HandleIntent).Methods("POST")
	intentAPI.HandleFunc("/{id}", services.IntentHandler.GetIntentStatus).Methods("GET")

	// Audit endpoints
	auditAPI := api.PathPrefix("/audit").Subrouter()
	auditAPI.Use(authMiddleware)
	auditAPI.HandleFunc("", services.AuditHandler.ListAuditEvents).Methods("GET")
	auditAPI.HandleFunc("/{id}", services.AuditHandler.GetAuditEvent).Methods("GET")
	auditAPI.HandleFunc("/report", services.AuditHandler.GenerateReport).Methods("POST")

	// Policy endpoints
	policyAPI := api.PathPrefix("/policies").Subrouter()
	policyAPI.Use(authMiddleware)
	policyAPI.HandleFunc("", services.PolicyHandler.ListPolicies).Methods("GET")
	policyAPI.HandleFunc("/{id}", services.PolicyHandler.GetPolicy).Methods("GET")
	policyAPI.HandleFunc("", services.PolicyHandler.CreatePolicy).Methods("POST")
	policyAPI.HandleFunc("/{id}", services.PolicyHandler.UpdatePolicy).Methods("PUT")
	policyAPI.HandleFunc("/{id}", services.PolicyHandler.DeletePolicy).Methods("DELETE")
	policyAPI.HandleFunc("/{id}/test", services.PolicyHandler.TestPolicy).Methods("POST")

	// Query endpoints
	queryAPI := api.PathPrefix("/query").Subrouter()
	queryAPI.Use(authMiddleware)
	queryAPI.HandleFunc("/execute", services.QueryHandler.ExecuteQuery).Methods("POST")
	queryAPI.HandleFunc("/cache/clear", services.QueryHandler.ClearCache).Methods("POST")

	// System endpoints (admin only)
	systemAPI := api.PathPrefix("/system").Subrouter()
	systemAPI.Use(authMiddleware, adminMiddleware)
	systemAPI.HandleFunc("/config", services.SystemHandler.GetConfig).Methods("GET")
	systemAPI.HandleFunc("/config", services.SystemHandler.UpdateConfig).Methods("PUT")
	systemAPI.HandleFunc("/stats", services.SystemHandler.GetStats).Methods("GET")
	systemAPI.HandleFunc("/users", services.SystemHandler.ListUsers).Methods("GET")

	// WebSocket endpoint for real-time updates
	router.HandleFunc("/ws", services.WebSocketHandler.HandleWebSocket)

	// Serve OpenAPI/Swagger documentation
	router.PathPrefix("/docs").Handler(http.StripPrefix("/docs",
		http.FileServer(http.Dir("./api/swagger-ui"))))
	router.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/openapi.yaml")
	})
}

type ServiceContainer struct {
	HealthHandler    *handlers.HealthHandler
	IntentHandler    *handlers.IntentHandler
	AuditHandler     *handlers.AuditHandler
	PolicyHandler    *handlers.PolicyHandler
	QueryHandler     *handlers.QueryHandler
	SystemHandler    *handlers.SystemHandler
	WebSocketHandler *handlers.WebSocketHandler
}

func NewServiceContainer(
	queryService *services.QueryService,
	intentService *services.IntentService,
	auditService *services.AuditService,
	policyClient *opa.Client,
) *ServiceContainer {
	healthHandler := handlers.NewHealthHandler(queryService)
	intentHandler := handlers.NewIntentHandler(intentService, auditService)
	auditHandler := handlers.NewAuditHandler(auditService)
	policyHandler := handlers.NewPolicyHandler(policyClient)
	queryHandler := handlers.NewQueryHandler(queryService)
	systemHandler := handlers.NewSystemHandler()
	wsHandler := handlers.NewWebSocketHandler()

	return &ServiceContainer{
		HealthHandler:    healthHandler,
		IntentHandler:    intentHandler,
		AuditHandler:     auditHandler,
		PolicyHandler:    policyHandler,
		QueryHandler:     queryHandler,
		SystemHandler:    systemHandler,
		WebSocketHandler: wsHandler,
	}
}

func adminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get user role from context
		role, ok := r.Context().Value("user_role").(string)
		if !ok || role != "admin" {
			http.Error(w, "Admin access required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
