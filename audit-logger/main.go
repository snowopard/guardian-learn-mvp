package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourcompany/agentic-gateway/audit-logger/internal/consumer"
	"github.com/yourcompany/agentic-gateway/audit-logger/internal/storage"
)

func main() {
	// Create storage backend
	storageBackend := storage.NewElasticsearchStorage("http://localhost:9200")

	// Create Kafka consumer
	kafkaConsumer := consumer.NewKafkaConsumer(
		[]string{"localhost:9092"},
		"agentic-audit-logs",
		"audit-consumer",
		storageBackend,
	)

	// Create context for cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consumer in goroutine
	go func() {
		log.Println("Starting audit logger consumer...")
		if err := kafkaConsumer.Start(ctx); err != nil {
			log.Printf("Consumer failed: %v", err)
		}
	}()

	// Start HTTP server for health checks
	go func() {
		startHTTPServer()
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	// Shutdown gracefully
	log.Println("Shutting down audit logger...")
	kafkaConsumer.Stop()
	cancel()

	// Give time for cleanup
	time.Sleep(5 * time.Second)
	log.Println("Audit logger stopped")
}

func startHTTPServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "healthy"}`))
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "ready"}`))
	})

	server := &http.Server{
		Addr:    ":8081",
		Handler: mux,
	}

	log.Println("Health server starting on :8081")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Health server failed: %v", err)
	}
}
