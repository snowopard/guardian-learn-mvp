package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/yourcompany/agentic-gateway/internal/services"
)

type AuditHandler struct {
	auditService *services.AuditService
}

func NewAuditHandler(auditService *services.AuditService) *AuditHandler {
	return &AuditHandler{
		auditService: auditService,
	}
}

func (h *AuditHandler) ListAuditEvents(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	userID := r.URL.Query().Get("user_id")
	entity := r.URL.Query().Get("entity")
	successParam := r.URL.Query().Get("success")

	var success *bool
	if successParam != "" {
		val := successParam == "true"
		success = &val
	}

	// Parse date range
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")

	var startTime, endTime time.Time
	if startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = t
		}
	}

	if endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = t
		}
	}

	// If no date range specified, default to last 24 hours
	if startTime.IsZero() && endTime.IsZero() {
		endTime = time.Now()
		startTime = endTime.Add(-24 * time.Hour)
	}

	// Build filter
	filter := services.AuditFilter{
		UserID:    userID,
		Entity:    entity,
		StartTime: startTime,
		EndTime:   endTime,
		Success:   success,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	}

	// Query audit events
	events, total, err := h.auditService.QueryEvents(r.Context(), filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := AuditListResponse{
		Events: events,
		Total:  total,
		Page:   page,
		Limit:  limit,
		Pages:  (total + limit - 1) / limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *AuditHandler) GetAuditEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	eventID := vars["id"]

	event, err := h.auditService.GetIntentEvent(r.Context(), eventID)
	if err != nil {
		http.Error(w, "Audit event not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}

func (h *AuditHandler) GenerateReport(w http.ResponseWriter, r *http.Request) {
	var req GenerateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate report type
	validTypes := map[string]bool{
		"hipaa":    true,
		"gdpr":     true,
		"pci_dss":  true,
		"security": true,
		"usage":    true,
	}

	if !validTypes[req.ReportType] {
		http.Error(w, "Invalid report type", http.StatusBadRequest)
		return
	}

	// Parse date range
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		http.Error(w, "Invalid start time", http.StatusBadRequest)
		return
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		http.Error(w, "Invalid end time", http.StatusBadRequest)
		return
	}

	// Generate report
	report, err := h.auditService.GenerateComplianceReport(r.Context(), req.ReportType, startTime, endTime)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}

// Request/Response types
type AuditListResponse struct {
	Events []services.AuditEvent `json:"events"`
	Total  int                   `json:"total"`
	Page   int                   `json:"page"`
	Limit  int                   `json:"limit"`
	Pages  int                   `json:"pages"`
}

type GenerateReportRequest struct {
	ReportType string `json:"report_type"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	Format     string `json:"format,omitempty"`
}

type GenerateReportResponse struct {
	ReportID string `json:"report_id"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Message  string `json:"message,omitempty"`
	Data     string `json:"data,omitempty"`
	Link     string `json:"link,omitempty"`
}
