package services

import (
	"context"
	"fmt"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/models"
	"github.com/yourcompany/agentic-gateway/pkg/opa"
)

type PolicyService struct {
	opaClient *opa.Client
}

func NewPolicyService(opaClient *opa.Client) *PolicyService {
	return &PolicyService{
		opaClient: opaClient,
	}
}

func (s *PolicyService) EvaluateIntent(ctx context.Context, intent models.Intent, user models.User) (bool, string, error) {
	input := map[string]interface{}{
		"intent": map[string]interface{}{
			"action":  intent.Action,
			"entity":  intent.Entity,
			"fields":  intent.Fields,
			"filters": intent.Filters,
			"limit":   intent.Limit,
		},
		"user": map[string]interface{}{
			"id":     user.ID,
			"role":   user.Role,
			"tenant": user.TenantID,
		},
		"timestamp": intent.Timestamp.Unix(),
	}

	result, err := s.opaClient.Evaluate(ctx, "agent_gateway/intent_auth", input)
	if err != nil {
		return false, "", fmt.Errorf("policy evaluation failed: %w", err)
	}

	return result.Result.Allowed, result.Result.Reason, nil
}

func (s *PolicyService) EvaluateRateLimit(ctx context.Context, userID, endpoint string, requestCount int) (bool, error) {
	input := map[string]interface{}{
		"user": map[string]interface{}{
			"id":   userID,
			"role": "ai_agent", // TODO: Get actual role
		},
		"endpoint":      endpoint,
		"request_count": requestCount,
		"timestamp":     time.Now().Unix(),
	}

	result, err := s.opaClient.Evaluate(ctx, "agent_gateway/rate_limit", input)
	if err != nil {
		return false, fmt.Errorf("rate limit evaluation failed: %w", err)
	}

	return result.Result.Allowed, nil
}

func (s *PolicyService) ApplyDataMasking(ctx context.Context, data []map[string]interface{}, entity string, userRole string) ([]map[string]interface{}, error) {
	input := map[string]interface{}{
		"data":      data,
		"entity":    entity,
		"user_role": userRole,
	}

	// This would call a data masking policy
	// For now, return the data as-is
	return data, nil
}

func (s *PolicyService) ValidateQuery(ctx context.Context, intent models.Intent) (bool, string, error) {
	input := map[string]interface{}{
		"intent": map[string]interface{}{
			"action":  intent.Action,
			"entity":  intent.Entity,
			"fields":  intent.Fields,
			"filters": intent.Filters,
			"limit":   intent.Limit,
		},
	}

	result, err := s.opaClient.Evaluate(ctx, "agent_gateway/query_validation", input)
	if err != nil {
		return false, "", fmt.Errorf("query validation failed: %w", err)
	}

	return result.Result.Allowed, result.Result.Reason, nil
}

func (s *PolicyService) CheckCompliance(ctx context.Context, intent models.Intent, user models.User) ([]string, error) {
	input := map[string]interface{}{
		"intent": map[string]interface{}{
			"action":  intent.Action,
			"entity":  intent.Entity,
			"fields":  intent.Fields,
			"filters": intent.Filters,
			"limit":   intent.Limit,
		},
		"user": map[string]interface{}{
			"id":     user.ID,
			"role":   user.Role,
			"tenant": user.TenantID,
		},
	}

	result, err := s.opaClient.Evaluate(ctx, "agent_gateway/compliance", input)
	if err != nil {
		return nil, fmt.Errorf("compliance check failed: %w", err)
	}

	// Extract compliance violations from result
	var violations []string
	if !result.Result.Allowed {
		violations = append(violations, result.Result.Reason)
	}

	return violations, nil
}

func (s *PolicyService) HealthCheck(ctx context.Context) error {
	return s.opaClient.HealthCheck(ctx)
}
