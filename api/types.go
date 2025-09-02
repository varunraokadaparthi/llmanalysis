package api

import (
	"time"

	"llmanalysis/llm"
)

// StartConversationRequest represents a request to start a new analysis conversation
type StartConversationRequest struct {
	ArtifactsDir string              `json:"artifacts_dir"`
	AnalysisType string              `json:"analysis_type,omitempty"`
	Config       *llm.AnalysisConfig `json:"config,omitempty"`
}

// StartConversationResponse represents the response from starting a new conversation
type StartConversationResponse struct {
	ConversationID  string `json:"conversation_id"`
	InitialAnalysis string `json:"initial_analysis"`
	Status          string `json:"status"`
	Error           string `json:"error,omitempty"`
}

// SendMessageRequest represents a request to send a message in an existing conversation
type SendMessageRequest struct {
	Message string `json:"message"`
}

// SendMessageResponse represents the response from sending a message
type SendMessageResponse struct {
	Response string `json:"response"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}

// ConversationInfo represents information about a conversation
type ConversationInfo struct {
	ConversationID string    `json:"conversation_id"`
	CreatedAt      time.Time `json:"created_at"`
	LastAccessed   time.Time `json:"last_accessed"`
	MessageCount   int       `json:"message_count"`
	Status         string    `json:"status"`
}

// HealthResponse represents the server health status
type HealthResponse struct {
	Status              string        `json:"status"`
	Uptime              time.Duration `json:"uptime"`
	ActiveConversations int           `json:"active_conversations"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error  string `json:"error"`
	Status string `json:"status"`
	Code   int    `json:"code,omitempty"`
}
