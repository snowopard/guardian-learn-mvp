package parser

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/models"
)

type IntentParser struct {
	allowedEntities map[string]bool
	allowedFields   map[string][]string
	maxLimit        int
}

func NewIntentParser(allowedEntities []string, allowedFields map[string][]string) *IntentParser {
	entityMap := make(map[string]bool)
	for _, entity := range allowedEntities {
		entityMap[entity] = true
	}

	return &IntentParser{
		allowedEntities: entityMap,
		allowedFields:   allowedFields,
		maxLimit:        1000,
	}
}

func (p *IntentParser) Parse(ctx context.Context, intent models.Intent) (*models.SafeQuery, error) {
	// Validate entity
	if !p.allowedEntities[intent.Entity] {
		return nil, fmt.Errorf("entity not allowed: %s", intent.Entity)
	}

	// Validate and sanitize fields
	safeFields := p.validateFields(intent.Entity, intent.Fields)
	if len(safeFields) == 0 {
		return nil, fmt.Errorf("no valid fields specified for entity: %s", intent.Entity)
	}

	// Apply limit constraints
	limit := intent.Limit
	if limit <= 0 || limit > p.maxLimit {
		limit = p.maxLimit
	}

	// Build parameterized query
	query, params := p.buildQuery(intent.Entity, safeFields, intent.Filters, limit)

	return &models.SafeQuery{
		SQL:        query,
		Parameters: params,
		QueryType:  intent.Action,
		PreparedAt: time.Now(),
	}, nil
}

func (p *IntentParser) buildQuery(entity string, fields []string, filters map[string]string, limit int) (string, []interface{}) {
	var params []interface{}
	var whereClauses []string

	// Safe field selection
	safeFieldList := strings.Join(fields, ", ")

	// Build WHERE clause with parameterization
	for field, value := range filters {
		if p.isAllowedField(entity, field) {
			whereClauses = append(whereClauses, fmt.Sprintf("%s = ?", field))
			params = append(params, value)
		}
	}

	baseQuery := fmt.Sprintf("SELECT %s FROM %s", safeFieldList, entity)
	if len(whereClauses) > 0 {
		baseQuery += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT %d", limit)
	}

	return baseQuery, params
}

func (p *IntentParser) validateFields(entity string, fields []string) []string {
	allowed := p.allowedFields[entity]
	if len(allowed) == 0 {
		return fields // All fields allowed if none specified
	}

	var safeFields []string
	for _, field := range fields {
		for _, allowedField := range allowed {
			if field == allowedField {
				safeFields = append(safeFields, field)
				break
			}
		}
	}
	return safeFields
}

func (p *IntentParser) isAllowedField(entity, field string) bool {
	allowed := p.allowedFields[entity]
	if len(allowed) == 0 {
		return true
	}

	for _, f := range allowed {
		if f == field {
			return true
		}
	}
	return false
}
