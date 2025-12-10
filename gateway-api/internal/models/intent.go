package models

import (
	"time"
)

type Intent struct {
	ID        string            `json:"id"`
	Action    string            `json:"action"`    // "query", "aggregate", "join"
	Entity    string            `json:"entity"`    // "users", "orders", "patients"
	Filters   map[string]string `json:"filters"`   // {"status": "active", "date": "2025-12"}
	Fields    []string          `json:"fields"`    // ["id", "name", "amount"]
	Limit     int               `json:"limit"`     // 100
	UserID    string            `json:"user_id"`   // For RBAC
	TenantID  string            `json:"tenant_id"` // Multi-tenancy
	Timestamp time.Time         `json:"timestamp"`
	SessionID string            `json:"session_id"`
}

type SafeQuery struct {
	SQL        string        `json:"sql"`
	Parameters []interface{} `json:"parameters"`
	QueryType  string        `json:"query_type"`
	CacheKey   string        `json:"cache_key"`
	PreparedAt time.Time     `json:"prepared_at"`
}

type IntentResponse struct {
	ID           string     `json:"id"`
	Status       string     `json:"status"`
	Query        *SafeQuery `json:"query,omitempty"`
	Error        string     `json:"error,omitempty"`
	RowsAffected int        `json:"rows_affected,omitempty"`
	DurationMs   int64      `json:"duration_ms"`
	Cached       bool       `json:"cached"`
}
