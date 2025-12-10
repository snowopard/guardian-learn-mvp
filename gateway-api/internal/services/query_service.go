package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/database"
	"github.com/yourcompany/agentic-gateway/internal/models"
)

type QueryService struct {
	db *sql.DB
}

func NewQueryService(db *database.DB) *QueryService {
	return &QueryService{
		db: db.Conn,
	}
}

func (s *QueryService) ExecuteQuery(ctx context.Context, query *models.SafeQuery) ([]map[string]interface{}, error) {
	startTime := time.Now()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Execute query
	rows, err := s.db.QueryContext(ctx, query.SQL, query.Parameters...)
	if err != nil {
		return nil, fmt.Errorf("database query failed: %w", err)
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	// Prepare scan values
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range columns {
		valuePtrs[i] = &values[i]
	}

	var results []map[string]interface{}

	// Iterate through rows
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}

		// Convert row to map
		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]

			// Handle NULL values
			if val == nil {
				row[col] = nil
				continue
			}

			// Convert bytes to string
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}

		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	// Log performance
	duration := time.Since(startTime)
	if duration > 1*time.Second {
		// Log slow query
		fmt.Printf("Slow query detected: %s (took %v)\n", query.SQL, duration)
	}

	return results, nil
}

func (s *QueryService) ExecuteReadOnly(ctx context.Context, query *models.SafeQuery) ([]map[string]interface{}, error) {
	// Validate it's a read-only query
	if query.QueryType != "query" && query.QueryType != "select" {
		return nil, fmt.Errorf("only read queries are allowed")
	}

	return s.ExecuteQuery(ctx, query)
}

func (s *QueryService) BeginTransaction(ctx context.Context) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, nil)
}

func (s *QueryService) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.db.PingContext(ctx)
}
