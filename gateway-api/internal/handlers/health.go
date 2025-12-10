package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/services"
)

type HealthHandler struct {
	queryService *services.QueryService
	startTime    time.Time
}

func NewHealthHandler(queryService *services.QueryService) *HealthHandler {
	return &HealthHandler{
		queryService: queryService,
		startTime:    time.Now(),
	}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	health := HealthResponse{
		Status:  "healthy",
		Version: "1.0.0",
		Uptime:  time.Since(h.StartTime).String(),
	}

	// Check database connection
	ctx := r.Context()
	if err := h.queryService.HealthCheck(ctx); err != nil {
		health.Status = "unhealthy"
		health.Database = "unhealthy"
		health.Message = "Database connection failed"
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		health.Database = "healthy"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

func (h *HealthHandler) ReadyCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ready := ReadyResponse{
		Status: "ready",
		Checks: []HealthCheck{
			{
				Name:   "database",
				Status: "healthy",
			},
			{
				Name:   "cache",
				Status: "healthy",
			},
			{
				Name:   "policy_engine",
				Status: "healthy",
			},
		},
	}

	// Check database
	if err := h.queryService.HealthCheck(ctx); err != nil {
		ready.Status = "not_ready"
		ready.Checks[0].Status = "unhealthy"
		ready.Checks[0].Error = err.Error()
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	// TODO: Check other dependencies

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ready)
}

func (h *HealthHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	// Prometheus metrics endpoint
	// This would be handled by prometheus client library
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("# Agentic Gateway Metrics\n"))
}

type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Uptime    string `json:"uptime"`
	Database  string `json:"database,omitempty"`
	Message   string `json:"message,omitempty"`
	Timestamp string `json:"timestamp"`
}

type ReadyResponse struct {
	Status string        `json:"status"`
	Checks []HealthCheck `json:"checks"`
}

type HealthCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}
