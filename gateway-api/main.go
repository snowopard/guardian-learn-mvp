package main

import (
	"log"
	"os"

	"github.com/yourcompany/agentic-gateway/cmd/gateway"
)

func main() {
	// Set up logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetOutput(os.Stdout)

	// Run the gateway
	if err := gateway.Execute(); err != nil {
		log.Fatalf("Failed to start gateway: %v", err)
	}
}
