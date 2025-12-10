package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
)

func main() {
	// Create router
	router := mux.NewRouter()

	// Health endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "healthy"}`))
	})

	// Policy evaluation endpoint
	router.HandleFunc("/v1/data/{policy:.+}", evaluatePolicy).Methods("POST")

	// Policy management endpoints
	router.HandleFunc("/v1/policies", listPolicies).Methods("GET")
	router.HandleFunc("/v1/policies/{id}", getPolicy).Methods("GET")
	router.HandleFunc("/v1/policies/{id}", upsertPolicy).Methods("PUT")
	router.HandleFunc("/v1/policies/{id}", deletePolicy).Methods("DELETE")

	// Create server
	server := &http.Server{
		Addr:         ":8181",
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Println("Policy engine starting on :8181")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Policy engine stopped")
}

func evaluatePolicy(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement policy evaluation
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"result": {"allow": true}}`))
}

func listPolicies(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement policy listing
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"result": []}`))
}

func getPolicy(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement policy retrieval
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"result": {}}`))
}

func upsertPolicy(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement policy upsert
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"result": {"id": "new-policy"}}`))
}

func deletePolicy(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement policy deletion
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"result": {}}`))
}
