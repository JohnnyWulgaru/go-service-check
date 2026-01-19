package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	configFlag := flag.String("config", "", "path to the JSON configuration file")
	bindAddr := flag.String("bind", "", "IP address to bind to")
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	configPath := *configFlag
	if configPath == "" {
		configPath = os.Getenv("SERVICE_CHECK_CONFIG")
	}
	if configPath == "" {
		configPath = "config.json"
	}
	log.Println("Using configuration file:", configPath)

	configuration, err := loadConfiguration(configPath)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	server := createServer(configuration)

	mux := http.NewServeMux()
	mux.HandleFunc("/services", server.handleServices)
	mux.HandleFunc("/services/", server.handleServiceByName)

	addr := fmt.Sprintf("%s:%d", *bindAddr, *port)

	// Create HTTP server with timeouts
	httpServer := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel to listen for interrupt or terminate signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	serverErrChan := make(chan error, 1)
	go func() {
		log.Printf("Starting server on %s\n", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrChan <- err
		}
	}()

	// Wait for interrupt signal or server error
	select {
	case err := <-serverErrChan:
		_, _ = fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	case sig := <-sigChan:
		log.Printf("Received signal: %v. Shutting down gracefully...\n", sig)

		// Create context with timeout for graceful shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Shutdown the server
		if err := httpServer.Shutdown(ctx); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error during server shutdown: %v\n", err)
			os.Exit(1)
		}

		log.Println("Server shut down successfully")
	}
}
