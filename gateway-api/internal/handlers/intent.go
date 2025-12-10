package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/yourcompany/agentic-gateway/internal/models"
	"github.com/yourcompany/agentic-gateway/internal/services"
)

type IntentHandler struct {
	intentService *services.IntentService
	auditService  *services.AuditService
}

func NewIntentHandler(intentService *services.IntentService, auditService *services.AuditService) *IntentHandler {
	return &IntentHandler{
		intentService: intentService,
		auditService:  auditService,
	}
}

func (h *IntentHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/intent", h.HandleIntent).Methods("POST")
	router.HandleFunc("/api/v1/intent/{id}", h.GetIntentStatus).Methods("GET")
}

func (h *IntentHandler) HandleIntent(w http.ResponseWriter, r *http.Request) {
	var intent models.Intent
	if err := json.NewDecoder(r.Body).Decode(&intent); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Extract user from context (set by auth middleware)
	userID := r.Context().Value("user_id").(string)
	intent.UserID = userID

	// Process intent
	result, err := h.intentService.ProcessIntent(r.Context(), intent)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *IntentHandler) GetIntentStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	intentID := vars["id"]

	status, err := h.intentService.GetIntentStatus(r.Context(), intentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
