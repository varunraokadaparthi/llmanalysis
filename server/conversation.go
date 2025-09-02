package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"llmanalysis/aggregator"
	"llmanalysis/analysisengine"
	"llmanalysis/llm"
	"llmanalysis/llm/tools"

	"github.com/google/uuid"
	"google.golang.org/genai"
)

// ConversationContext holds the state for an ongoing conversation
type ConversationContext struct {
	ID            string
	Contents      []*genai.Content
	CollectedData *aggregator.AggregatedData
	Config        *llm.AnalysisConfig
	AnalysisType  string
	CreatedAt     time.Time
	LastAccessed  time.Time
	MessageCount  int
}

// ConversationManager manages conversation contexts and lifecycle
type ConversationManager struct {
	conversations map[string]*ConversationContext
	mutex         sync.RWMutex
	engine        *analysisengine.Engine
	maxAge        time.Duration
	cleanupTicker *time.Ticker
}

// NewConversationManager creates a new conversation manager
func NewConversationManager(engine *analysisengine.Engine) *ConversationManager {
	cm := &ConversationManager{
		conversations: make(map[string]*ConversationContext),
		engine:        engine,
		maxAge:        2 * time.Hour, // Conversations expire after 2 hours
	}

	// Start cleanup routine
	cm.cleanupTicker = time.NewTicker(30 * time.Minute)
	go cm.cleanupRoutine()

	return cm
}

// StartConversation starts a new analysis conversation
func (cm *ConversationManager) StartConversation(ctx context.Context, artifactsDir, analysisType string, config *llm.AnalysisConfig) (*ConversationContext, string, error) {
	// Collect artifacts data
	data, err := cm.engine.AggregatorService().Collect(ctx, artifactsDir)
	if err != nil {
		return nil, "", fmt.Errorf("failed to collect artifacts: %w", err)
	}

	// Set collected data for tools
	tools.SetCollectedData(data)

	// Prepare initial prompt
	promptTemplate := cm.getPromptTemplate(analysisType)
	vars := data.Metadata
	if vars == nil {
		vars = make(map[string]any)
	}
	vars["AnalysisType"] = analysisType
	vars["Artifacts"] = data.Logs

	userPrompt, llmConfig, err := cm.engine.PromptStore().RenderPrompt(promptTemplate, vars)
	if err != nil {
		return nil, "", fmt.Errorf("failed to render prompt: %w", err)
	}

	// Override config if provided
	if config != nil {
		if config.Temperature != nil {
			llmConfig.Temperature = config.Temperature
		}
		if config.MaxTokens != nil {
			llmConfig.MaxTokens = config.MaxTokens
		}
		if config.SystemInstruction != nil {
			llmConfig.SystemInstruction = config.SystemInstruction
		}
		llmConfig.EnableTools = config.EnableTools
	}

	// Get initial analysis
	result, err := cm.engine.LLMClient().Analyze(ctx, userPrompt, llmConfig)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get initial analysis: %w", err)
	}

	// Create conversation context
	conversationID := uuid.New().String()
	conversation := &ConversationContext{
		ID:            conversationID,
		Contents:      []*genai.Content{genai.NewUserContentFromText(userPrompt)},
		CollectedData: data,
		Config:        llmConfig,
		AnalysisType:  analysisType,
		CreatedAt:     time.Now(),
		LastAccessed:  time.Now(),
		MessageCount:  1,
	}

	// Store conversation
	cm.mutex.Lock()
	cm.conversations[conversationID] = conversation
	cm.mutex.Unlock()

	return conversation, result.Content, nil
}

// SendMessage sends a message in an existing conversation
func (cm *ConversationManager) SendMessage(ctx context.Context, conversationID, message string) (string, error) {
	// Get conversation
	cm.mutex.RLock()
	conversation, exists := cm.conversations[conversationID]
	cm.mutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("conversation not found: %s", conversationID)
	}

	// Update last accessed time
	conversation.LastAccessed = time.Now()
	conversation.MessageCount++

	// Set collected data for this conversation
	tools.SetCollectedData(conversation.CollectedData)

	// Analyze with conversation context
	result, updatedContents, err := cm.engine.LLMClient().AnalyzeWithContext(ctx, message, conversation.Contents, conversation.Config)
	if err != nil {
		return "", fmt.Errorf("failed to analyze message: %w", err)
	}

	// Update conversation context
	cm.mutex.Lock()
	conversation.Contents = updatedContents
	cm.mutex.Unlock()

	return result.Content, nil
}

// GetConversation retrieves conversation information
func (cm *ConversationManager) GetConversation(conversationID string) (*ConversationContext, error) {
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	conversation, exists := cm.conversations[conversationID]
	if !exists {
		return nil, fmt.Errorf("conversation not found: %s", conversationID)
	}

	return conversation, nil
}

// GetActiveConversationCount returns the number of active conversations
func (cm *ConversationManager) GetActiveConversationCount() int {
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()
	return len(cm.conversations)
}

// Stop stops the conversation manager and cleanup routine
func (cm *ConversationManager) Stop() {
	if cm.cleanupTicker != nil {
		cm.cleanupTicker.Stop()
	}
}

// cleanupRoutine removes old conversations
func (cm *ConversationManager) cleanupRoutine() {
	for range cm.cleanupTicker.C {
		cm.cleanup()
	}
}

// cleanup removes conversations older than maxAge
func (cm *ConversationManager) cleanup() {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	cutoff := time.Now().Add(-cm.maxAge)
	for id, conversation := range cm.conversations {
		if conversation.LastAccessed.Before(cutoff) {
			delete(cm.conversations, id)
		}
	}
}

// getPromptTemplate returns the appropriate prompt template for the analysis type
func (cm *ConversationManager) getPromptTemplate(analysisType string) string {
	switch analysisType {
	case "provisioning":
		return "provisioning-default"
	case "infrastructure":
		return "infrastructure-default"
	case "test":
		return "test-default"
	case "cleanup":
		return "cleanup-default"
	case "upgrade":
		return "upgrade-default"
	default:
		return "test-default" // Default for most failures
	}
}
