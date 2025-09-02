package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"llmanalysis/analysisengine"
	"llmanalysis/server"
)

func main() {
	// Parse command line flags
	var (
		port   = flag.String("port", "8080", "Port to listen on")
		apiKey = flag.String("api-key", os.Getenv("GEMINI_API_KEY"), "Gemini API key")
		model  = flag.String("model", "gemini-1.5-pro", "LLM model to use")
	)
	flag.Parse()

	// Validate required configuration
	if *apiKey == "" {
		log.Fatal("GEMINI_API_KEY is required (set via environment variable or --api-key flag)")
	}

	// Create analysis engine
	ctx := context.Background()
	engineConfig := &analysisengine.Config{
		APIKey:      *apiKey,
		Model:       *model,
		EnableTools: true,
		LogLevel:    "info",
	}

	engine, err := analysisengine.New(ctx, engineConfig)
	if err != nil {
		log.Fatalf("Failed to create analysis engine: %v", err)
	}

	// Create and start server
	srv := server.NewServer(engine, *port)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down server...")
		srv.Stop()
		os.Exit(0)
	}()

	// Start server
	log.Printf("Starting LLM Analysis Server on port %s", *port)
	log.Printf("API endpoints:")
	log.Printf("  POST   /api/v1/conversations")
	log.Printf("  GET    /api/v1/conversations/{id}")
	log.Printf("  POST   /api/v1/conversations/{id}/messages")
	log.Printf("  GET    /api/v1/health")
	log.Printf("")
	log.Printf("Example usage:")
	log.Printf("  curl -X POST http://localhost:%s/api/v1/conversations \\", *port)
	log.Printf("    -H 'Content-Type: application/json' \\")
	log.Printf("    -d '{\"artifacts_dir\":\"/path/to/artifacts\",\"analysis_type\":\"test\"}'")
	log.Printf("")

	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
