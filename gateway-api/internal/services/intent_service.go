package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/models"
	"github.com/yourcompany/agentic-gateway/internal/parser"
	"github.com/yourcompany/agentic-gateway/pkg/opa"
)

type IntentService struct {
	parser       *parser.IntentParser
	queryService *QueryService
	auditService *AuditService
	policyClient *opa.Client
	cache        CacheService
}

func NewIntentService(
	parser *parser.IntentParser,
	queryService *QueryService,
	auditService *AuditService,
	policyClient *opa.Client,
	cache CacheService,
) *IntentService {
	return &IntentService{
		parser:       parser,
		queryService: queryService,
		auditService: auditService,
		policyClient: policyClient,
		cache:        cache,
	}
}

func (s *IntentService) ProcessIntent(ctx context.Context, intent models.Intent) (*models.IntentResponse, error) {
	startTime := time.Now()

	// Generate intent ID
	intentID := generateIntentID(intent)

	// Authorize intent with OPA
	if err := s.authorizeIntent(ctx, intent); err != nil {
		s.auditService.LogFailedIntent(ctx, intent, err)
		return nil, fmt.Errorf("authorization failed: %w", err)
	}

	// Parse intent to safe query
	safeQuery, err := s.parser.Parse(ctx, intent)
	if err != nil {
		s.auditService.LogFailedIntent(ctx, intent, err)
		return nil, fmt.Errorf("intent parsing failed: %w", err)
	}

	// Check cache for read queries
	if intent.Action == "query" {
		if cached, found := s.cache.Get(ctx, safeQuery.CacheKey); found {
			duration := time.Since(startTime).Milliseconds()

			response := &models.IntentResponse{
				ID:           intentID,
				Status:       "completed",
				Query:        safeQuery,
				RowsAffected: len(cached),
				DurationMs:   duration,
				Cached:       true,
			}

			s.auditService.LogSuccessfulIntent(ctx, intent, safeQuery, duration, len(cached), true)
			return response, nil
		}
	}

	// Execute query
	rows, err := s.queryService.ExecuteQuery(ctx, safeQuery)
	duration := time.Since(startTime).Milliseconds()

	if err != nil {
		s.auditService.LogFailedIntent(ctx, intent, err)
		return nil, fmt.Errorf("query execution failed: %w", err)
	}

	// Cache results for read queries
	if intent.Action == "query" && len(rows) > 0 {
		s.cache.Set(ctx, safeQuery.CacheKey, rows, 5*time.Minute)
	}

	response := &models.IntentResponse{
		ID:           intentID,
		Status:       "completed",
		Query:        safeQuery,
		RowsAffected: len(rows),
		DurationMs:   duration,
		Cached:       false,
	}

	s.auditService.LogSuccessfulIntent(ctx, intent, safeQuery, duration, len(rows), false)

	return response, nil
}

func (s *IntentService) authorizeIntent(ctx context.Context, intent models.Intent) error {
	// Prepare policy input
	input := map[string]interface{}{
		"intent": intent,
		"user": map[string]interface{}{
			"id":     intent.UserID,
			"role":   "ai_agent", // TODO: Get from auth context
			"tenant": intent.TenantID,
		},
		"timestamp": time.Now().Unix(),
	}

	// Evaluate policy
	result, err := s.policyClient.Evaluate(ctx, "agent_gateway/intent_auth", input)
	if err != nil {
		return fmt.Errorf("policy evaluation failed: %w", err)
	}

	if !result.Allowed {
		return fmt.Errorf("intent not authorized: %s", result.Reason)
	}

	return nil
}

func (s *IntentService) GetIntentStatus(ctx context.Context, intentID string) (*models.IntentResponse, error) {
	// Get from audit logs or cache
	event, err := s.auditService.GetIntentEvent(ctx, intentID)
	if err != nil {
		return nil, fmt.Errorf("intent not found: %w", err)
	}

	// Reconstruct intent from audit event
	var intent models.Intent
	if err := json.Unmarshal(event.Intent, &intent); err != nil {
		return nil, fmt.Errorf("failed to parse intent: %w", err)
	}

	response := &models.IntentResponse{
		ID:           intentID,
		Status:       mapStatus(event.Success),
		RowsAffected: event.RowsAffected,
		DurationMs:   event.DurationMs,
		Cached:       false, // TODO: Determine from cache
	}

	if event.ErrorMessage != "" {
		response.Error = event.ErrorMessage
	}

	return response, nil
}

func generateIntentID(intent models.Intent) string {
	data := fmt.Sprintf("%s-%s-%s-%d", intent.Action, intent.Entity, intent.UserID, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:16])
}

func mapStatus(success bool) string {
	if success {
		return "completed"
	}
	return "failed"
}
