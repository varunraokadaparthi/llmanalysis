package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"llmanalysis/client"
	"llmanalysis/llm"
)

func main() {
	// Parse command line flags
	var (
		serverURL      = flag.String("server", "http://localhost:8080", "Server URL")
		conversationID = flag.String("conversation-id", "", "Existing conversation ID (for continuing conversation)")
		message        = flag.String("message", "", "Message to send (for continuing conversation)")
		artifactsDir   = flag.String("artifacts-dir", "", "Directory containing CI artifacts (for new conversation)")
		analysisType   = flag.String("analysis-type", "test", "Type of analysis (provisioning, infrastructure, test, cleanup, upgrade)")
		temperature    = flag.Float64("temperature", 0.2, "Model temperature (0.0-1.0)")
		maxTokens      = flag.Int("max-tokens", 8192, "Maximum output tokens")
		health         = flag.Bool("health", false, "Check server health")
		info           = flag.Bool("info", false, "Get conversation info (requires --conversation-id)")
	)
	flag.Parse()

	// Create client
	c := client.NewClient(*serverURL)

	// Handle health check
	if *health {
		healthResp, err := c.GetHealth()
		if err != nil {
			log.Fatalf("Failed to get health: %v", err)
		}
		fmt.Printf("Server Status: %s\n", healthResp.Status)
		fmt.Printf("Uptime: %v\n", healthResp.Uptime)
		fmt.Printf("Active Conversations: %d\n", healthResp.ActiveConversations)
		return
	}

	// Handle conversation info
	if *info {
		if *conversationID == "" {
			log.Fatal("--conversation-id is required when using --info")
		}
		infoResp, err := c.GetConversationInfo(*conversationID)
		if err != nil {
			log.Fatalf("Failed to get conversation info: %v", err)
		}
		fmt.Printf("Conversation ID: %s\n", infoResp.ConversationID)
		fmt.Printf("Created At: %v\n", infoResp.CreatedAt)
		fmt.Printf("Last Accessed: %v\n", infoResp.LastAccessed)
		fmt.Printf("Message Count: %d\n", infoResp.MessageCount)
		fmt.Printf("Status: %s\n", infoResp.Status)
		return
	}

	// Handle continuing conversation
	if *conversationID != "" {
		if *message == "" {
			log.Fatal("--message is required when using --conversation-id")
		}

		response, err := c.SendMessage(*conversationID, *message)
		if err != nil {
			log.Fatalf("Failed to send message: %v", err)
		}

		fmt.Printf("Response:\n%s\n", response)
		return
	}

	// Handle new conversation
	if *artifactsDir == "" {
		printUsage()
		os.Exit(1)
	}

	// Create LLM config
	tempFloat32 := float32(*temperature)
	config := &llm.AnalysisConfig{
		Temperature: &tempFloat32,
		MaxTokens:   maxTokens,
		EnableTools: true,
	}

	// Start new conversation
	conversationIDResp, initialAnalysis, err := c.StartConversation(*artifactsDir, *analysisType, config)
	if err != nil {
		log.Fatalf("Failed to start conversation: %v", err)
	}

	fmt.Printf("Conversation ID: %s\n", conversationIDResp)
	fmt.Printf("\nInitial Analysis:\n%s\n", initialAnalysis)
	fmt.Printf("\nTo continue this conversation, use:\n")
	fmt.Printf("  %s --server=%s --conversation-id=%s --message=\"your question\"\n",
		os.Args[0], *serverURL, conversationIDResp)
}

func printUsage() {
	fmt.Printf(`LLM Analysis Client

USAGE:
    %s [flags]

EXAMPLES:
    # Start new analysis
    %s --server=http://localhost:8080 --artifacts-dir=/path/to/artifacts --analysis-type=test

    # Continue conversation
    %s --server=http://localhost:8080 --conversation-id=abc-123 --message="Can you explain more?"

    # Check server health
    %s --server=http://localhost:8080 --health

    # Get conversation info
    %s --server=http://localhost:8080 --conversation-id=abc-123 --info

FLAGS:
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
	flag.PrintDefaults()
}
