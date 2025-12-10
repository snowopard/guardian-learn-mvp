package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/yourcompany/agentic-gateway/internal/models"
	"github.com/yourcompany/agentic-gateway/internal/services"
)

type QueryHandler struct {
	queryService *services.QueryService
	cacheService *services.CacheService
}

func NewQueryHandler(queryService *services.QueryService, cacheService *services.CacheService) *QueryHandler {
	return &QueryHandler{
		queryService: queryService,
		cacheService: cacheService,
	}
}

func (h *QueryHandler) ExecuteQuery(w http.ResponseWriter, r *http.Request) {
	var req models.QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user from context
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Execute query
	result, err := h.queryService.ExecuteSafeQuery(r.Context(), &req, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := models.APIResponse{
		Success: true,
		Data:    result,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *QueryHandler) ClearCache(w http.ResponseWriter, r *http.Request) {
	entity := r.URL.Query().Get("entity")
	userID := r.URL.Query().Get("user_id")

	if entity != "" && userID != "" {
		// Clear cache for specific entity and user
		if err := h.cacheService.Invalidate(r.Context(), entity, userID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// Clear all cache
		if err := h.cacheService.Clear(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	response := models.APIResponse{
		Success: true,
		Message: "Cache cleared successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *QueryHandler) GetCacheStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.cacheService.GetStats(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := models.APIResponse{
		Success: true,
		Data:    stats,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
