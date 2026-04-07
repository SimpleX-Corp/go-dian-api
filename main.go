// go-dian-api is a REST API service for DIAN Colombia electronic invoicing.
//
// It provides a clean JSON API that handles all complexity internally:
// - Builds UBL XML from simple JSON
// - Signs with XAdES-EPES
// - Calculates CUFE/CUDE
// - Sends to DIAN
// - Returns clean responses
//
// Usage:
//
//	CERT_PATH=cert.p12 CERT_PASS=secret DIAN_ENV=hab go run main.go
//
// Or with Docker:
//
//	docker run -v /path/to/cert.p12:/cert.p12 \
//	  -e CERT_PATH=/cert.p12 \
//	  -e CERT_PASS=secret \
//	  -e DIAN_ENV=prod \
//	  -p 8080:8080 \
//	  go-dian-api
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SimpleX-Corp/go-dian-api/config"
	"github.com/SimpleX-Corp/go-dian-api/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create and start server
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Starting DIAN API server on %s", cfg.Address)
		if err := srv.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down...")
	srv.Shutdown()
}
