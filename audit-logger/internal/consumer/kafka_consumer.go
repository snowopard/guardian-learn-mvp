package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/yourcompany/agentic-gateway/audit-logger/internal/models"
	"github.com/yourcompany/agentic-gateway/audit-logger/internal/storage"
)

type KafkaConsumer struct {
	reader    *kafka.Reader
	storage   storage.Storage
	batchSize int
	batchWait time.Duration
	stopChan  chan struct{}
}

func NewKafkaConsumer(brokers []string, topic string, groupID string, storage storage.Storage) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	})

	return &KafkaConsumer{
		reader:    reader,
		storage:   storage,
		batchSize: 100,
		batchWait: 5 * time.Second,
		stopChan:  make(chan struct{}),
	}
}

func (kc *KafkaConsumer) Start(ctx context.Context) error {
	log.Println("Starting Kafka consumer")

	var batch []models.AuditEvent
	batchTimer := time.NewTimer(kc.batchWait)

	for {
		select {
		case <-ctx.Done():
			return kc.reader.Close()
		case <-kc.stopChan:
			return kc.reader.Close()
		default:
			m, err := kc.reader.FetchMessage(ctx)
			if err != nil {
				log.Printf("Error fetching message: %v", err)
				continue
			}

			var event models.AuditEvent
			if err := json.Unmarshal(m.Value, &event); err != nil {
				log.Printf("Error unmarshaling audit event: %v", err)
				continue
			}

			batch = append(batch, event)

			// Commit offset
			if err := kc.reader.CommitMessages(ctx, m); err != nil {
				log.Printf("Error committing offset: %v", err)
			}

			// Process batch when full or timer expires
			select {
			case <-batchTimer.C:
				if len(batch) > 0 {
					kc.processBatch(ctx, batch)
					batch = nil
				}
				batchTimer.Reset(kc.batchWait)
			default:
				if len(batch) >= kc.batchSize {
					kc.processBatch(ctx, batch)
					batch = nil
					batchTimer.Reset(kc.batchWait)
				}
			}
		}
	}
}

func (kc *KafkaConsumer) processBatch(ctx context.Context, batch []models.AuditEvent) {
	log.Printf("Processing batch of %d audit events", len(batch))

	// Store in multiple backends concurrently
	done := make(chan error, 3)

	go func() {
		done <- kc.storage.StoreBatch(ctx, batch)
	}()

	// Export to SIEM systems (concurrently)
	if exporter, ok := kc.storage.(storage.Exporter); ok {
		go func() {
			done <- exporter.ExportBatch(ctx, batch)
		}()
	}

	// Wait for all storage operations
	for i := 0; i < cap(done); i++ {
		if err := <-done; err != nil {
			log.Printf("Error storing batch: %v", err)
		}
	}
}

func (kc *KafkaConsumer) Stop() {
	close(kc.stopChan)
}
