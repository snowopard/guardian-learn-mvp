package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/yourcompany/agentic-gateway/internal/models"
)

type AuditService struct {
	kafkaWriter *kafka.Writer
	repository  AuditRepository
}

type AuditRepository interface {
	StoreAuditEvent(ctx context.Context, event *models.AuditEvent) error
	GetAuditEvent(ctx context.Context, eventID string) (*models.AuditEvent, error)
	QueryAuditEvents(ctx context.Context, filter AuditFilter) ([]models.AuditEvent, int, error)
}

func NewAuditService() *AuditService {
	// Create Kafka writer
	writer := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    "agentic-audit-logs",
		Balancer: &kafka.LeastBytes{},
		Async:    true,
	}

	return &AuditService{
		kafkaWriter: writer,
	}
}

func (s *AuditService) LogIntent(ctx context.Context, intent models.Intent, query *models.SafeQuery, duration time.Duration, rows int, success bool, err error) {
	event := &models.AuditEvent{
		EventID:      generateEventID(),
		Timestamp:    time.Now(),
		UserID:       intent.UserID,
		SessionID:    intent.SessionID,
		Intent:       marshalIntent(intent),
		SQLHash:      hashSQL(query.SQL),
		SQLQuery:     query.SQL,
		Parameters:   marshalParameters(query.Parameters),
		RowsAffected: rows,
		DurationMs:   duration.Milliseconds(),
		Success:      success,
		ErrorMessage: getErrorMessage(err),
	}

	// Send to Kafka
	go s.sendToKafka(event)
}

func (s *AuditService) sendToKafka(event *models.AuditEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		fmt.Printf("Failed to marshal audit event: %v\n", err)
		return
	}

	msg := kafka.Message{
		Key:   []byte(event.EventID),
		Value: data,
		Time:  time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.kafkaWriter.WriteMessages(ctx, msg); err != nil {
		fmt.Printf("Failed to send audit event to Kafka: %v\n", err)
		// Fallback to file logging
		s.logToFile(event)
	}
}

func (s *AuditService) logToFile(event *models.AuditEvent) {
	data, _ := json.MarshalIndent(event, "", "  ")
	fmt.Printf("Audit Event (fallback):\n%s\n", string(data))
}

func generateEventID() string {
	return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}

func marshalIntent(intent models.Intent) json.RawMessage {
	data, _ := json.Marshal(intent)
	return data
}

func marshalParameters(params []interface{}) json.RawMessage {
	data, _ := json.Marshal(params)
	return data
}

func hashSQL(sql string) string {
	// Simple hash for now
	return fmt.Sprintf("%x", sha256.Sum256([]byte(sql)))
}

func getErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
