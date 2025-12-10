package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/auth"
	"github.com/yourcompany/agentic-gateway/internal/models"
)

type AuthHandler struct {
	authService *auth.AuthService
}

func NewAuthHandler(authService *auth.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: Validate credentials against database
	// For now, accept any email/password
	if req.Email == "" || req.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Generate token
	token, err := h.authService.GenerateToken(
		"user-123", // TODO: Get actual user ID
		req.Email,
		"ai_agent", // TODO: Get actual role
		"tenant-1", // TODO: Get actual tenant
	)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Create response
	response := models.LoginResponse{
		Token: token,
		User: models.UserResponse{
			ID:       "user-123",
			Username: req.Email,
			Email:    req.Email,
			Role:     "ai_agent",
			TenantID: "tenant-1",
			IsActive: true,
		},
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	// Get current token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	// Extract token
	tokenString := ""
	if strings.HasPrefix(authHeader, "Bearer ") {
		tokenString = strings.TrimPrefix(authHeader, "Bearer ")
	} else {
		tokenString = authHeader
	}

	// Validate current token
	claims, err := h.authService.ValidateToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	// Generate new token
	newToken, err := h.authService.GenerateToken(
		claims.UserID,
		claims.Username,
		claims.Role,
		claims.TenantID,
	)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"token":      newToken,
		"expires_at": time.Now().Add(24 * time.Hour),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// TODO: Invalidate token (add to blacklist)

	response := map[string]interface{}{
		"message": "Successfully logged out",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
