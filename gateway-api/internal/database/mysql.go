package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/yourcompany/agentic-gateway/internal/models"
)

type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) StoreAuditEvent(ctx context.Context, event *models.AuditEvent) error {
	query := `
		INSERT INTO audit_logs (
			id, event_id, user_id, session_id, intent,
			sql_hash, sql_query, parameters, rows_affected,
			duration_ms, success, error_message,
			ip_address, user_agent, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query,
		event.ID,
		event.EventID,
		event.UserID,
		event.SessionID,
		event.Intent,
		event.SQLHash,
		event.SQLQuery,
		event.Parameters,
		event.RowsAffected,
		event.DurationMs,
		event.Success,
		event.ErrorMessage,
		event.IPAddress,
		event.UserAgent,
		event.Timestamp,
	)

	return err
}

func (r *MySQLRepository) GetAuditEvent(ctx context.Context, eventID string) (*models.AuditEvent, error) {
	query := `
		SELECT id, event_id, user_id, session_id, intent,
			   sql_hash, sql_query, parameters, rows_affected,
			   duration_ms, success, error_message,
			   ip_address, user_agent, created_at
		FROM audit_logs
		WHERE event_id = ?
	`

	row := r.db.QueryRowContext(ctx, query, eventID)

	var event models.AuditEvent
	err := row.Scan(
		&event.ID,
		&event.EventID,
		&event.UserID,
		&event.SessionID,
		&event.Intent,
		&event.SQLHash,
		&event.SQLQuery,
		&event.Parameters,
		&event.RowsAffected,
		&event.DurationMs,
		&event.Success,
		&event.ErrorMessage,
		&event.IPAddress,
		&event.UserAgent,
		&event.Timestamp,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("audit event not found: %s", eventID)
	}

	return &event, err
}

func (r *MySQLRepository) QueryAuditEvents(ctx context.Context, filter models.AuditFilter) ([]models.AuditEvent, int, error) {
	// Build WHERE clause
	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if filter.UserID != "" {
		whereClauses = append(whereClauses, "user_id = ?")
		args = append(args, filter.UserID)
	}

	if filter.Entity != "" {
		whereClauses = append(whereClauses, "JSON_EXTRACT(intent, '$.entity') = ?")
		args = append(args, filter.Entity)
	}

	if !filter.StartTime.IsZero() {
		whereClauses = append(whereClauses, "created_at >= ?")
		args = append(args, filter.StartTime)
	}

	if !filter.EndTime.IsZero() {
		whereClauses = append(whereClauses, "created_at <= ?")
		args = append(args, filter.EndTime)
	}

	if filter.Success != nil {
		whereClauses = append(whereClauses, "success = ?")
		args = append(args, *filter.Success)
	}

	where := ""
	if len(whereClauses) > 0 {
		where = "WHERE " + join(whereClauses, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit_logs %s", where)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	query := fmt.Sprintf(`
		SELECT id, event_id, user_id, session_id, intent,
			   sql_hash, sql_query, parameters, rows_affected,
			   duration_ms, success, error_message,
			   ip_address, user_agent, created_at
		FROM audit_logs
		%s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var events []models.AuditEvent
	for rows.Next() {
		var event models.AuditEvent
		err := rows.Scan(
			&event.ID,
			&event.EventID,
			&event.UserID,
			&event.SessionID,
			&event.Intent,
			&event.SQLHash,
			&event.SQLQuery,
			&event.Parameters,
			&event.RowsAffected,
			&event.DurationMs,
			&event.Success,
			&event.ErrorMessage,
			&event.IPAddress,
			&event.UserAgent,
			&event.Timestamp,
		)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, event)
	}

	return events, total, nil
}

func (r *MySQLRepository) StoreQueryCache(ctx context.Context, cacheKey, queryHash, entity, userID string, result []byte, ttl time.Duration) error {
	query := `
		INSERT INTO query_cache (
			cache_key, query_hash, result, entity, user_id,
			created_at, expires_at, hit_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, 1)
		ON DUPLICATE KEY UPDATE
			result = VALUES(result),
			expires_at = VALUES(expires_at),
			hit_count = hit_count + 1,
			last_accessed = CURRENT_TIMESTAMP
	`

	expiresAt := time.Now().Add(ttl)
	_, err := r.db.ExecContext(ctx, query,
		cacheKey,
		queryHash,
		result,
		entity,
		userID,
		time.Now(),
		expiresAt,
	)

	return err
}

func (r *MySQLRepository) GetQueryCache(ctx context.Context, cacheKey string) ([]byte, error) {
	query := `
		SELECT result
		FROM query_cache
		WHERE cache_key = ? AND expires_at > ?
	`

	var result []byte
	err := r.db.QueryRowContext(ctx, query, cacheKey, time.Now()).Scan(&result)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return result, err
}

func (r *MySQLRepository) CleanupExpiredCache(ctx context.Context) error {
	query := "DELETE FROM query_cache WHERE expires_at <= ?"
	_, err := r.db.ExecContext(ctx, query, time.Now())
	return err
}

func join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}

	result := strs[0]
	for _, s := range strs[1:] {
		result += sep + s
	}
	return result
}
