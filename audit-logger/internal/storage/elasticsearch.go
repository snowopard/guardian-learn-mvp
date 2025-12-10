package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/yourcompany/agentic-gateway/audit-logger/internal/models"
)

type ElasticsearchStorage struct {
	client *elasticsearch.Client
	index  string
}

func NewElasticsearchStorage(url string) *ElasticsearchStorage {
	cfg := elasticsearch.Config{
		Addresses: []string{url},
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		panic(fmt.Sprintf("Error creating Elasticsearch client: %s", err))
	}

	return &ElasticsearchStorage{
		client: client,
		index:  "audit-logs",
	}
}

func (s *ElasticsearchStorage) Store(ctx context.Context, event *models.AuditEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal audit event: %w", err)
	}

	req := bytes.NewReader(data)
	res, err := s.client.Index(
		s.index,
		req,
		s.client.Index.WithContext(ctx),
		s.client.Index.WithDocumentID(event.ID),
	)

	if err != nil {
		return fmt.Errorf("failed to index document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error indexing document: %s", res.String())
	}

	return nil
}

func (s *ElasticsearchStorage) StoreBatch(ctx context.Context, events []models.AuditEvent) error {
	var buf bytes.Buffer

	for _, event := range events {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": s.index,
				"_id":    event.ID,
			},
		}

		metaJSON, err := json.Marshal(meta)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}

		buf.Write(metaJSON)
		buf.WriteByte('\n')

		eventJSON, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("failed to marshal event: %w", err)
		}

		buf.Write(eventJSON)
		buf.WriteByte('\n')
	}

	res, err := s.client.Bulk(
		&buf,
		s.client.Bulk.WithContext(ctx),
	)

	if err != nil {
		return fmt.Errorf("failed to bulk index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error in bulk operation: %s", res.String())
	}

	return nil
}

func (s *ElasticsearchStorage) Query(ctx context.Context, query map[string]interface{}) ([]models.AuditEvent, error) {
	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	res, err := s.client.Search(
		s.client.Search.WithContext(ctx),
		s.client.Search.WithIndex(s.index),
		s.client.Search.WithBody(bytes.NewReader(queryJSON)),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error searching: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	hits, ok := result["hits"].(map[string]interface{})["hits"].([]interface{})
	if !ok {
		return []models.AuditEvent{}, nil
	}

	var events []models.AuditEvent
	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})

		data, err := json.Marshal(source)
		if err != nil {
			continue
		}

		var event models.AuditEvent
		if err := json.Unmarshal(data, &event); err != nil {
			continue
		}

		events = append(events, event)
	}

	return events, nil
}

func (s *ElasticsearchStorage) CleanupOldData(ctx context.Context, olderThan time.Duration) error {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"timestamp": map[string]interface{}{
					"lt": time.Now().Add(-olderThan).Format(time.RFC3339),
				},
			},
		},
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		return fmt.Errorf("failed to marshal query: %w", err)
	}

	res, err := s.client.DeleteByQuery(
		[]string{s.index},
		bytes.NewReader(queryJSON),
		s.client.DeleteByQuery.WithContext(ctx),
		s.client.DeleteByQuery.WithRefresh(true),
	)

	if err != nil {
		return fmt.Errorf("failed to delete old data: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error deleting old data: %s", res.String())
	}

	return nil
}
