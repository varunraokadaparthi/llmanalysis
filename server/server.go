package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"llmanalysis/analysisengine"
	"llmanalysis/api"
)

// Server represents the HTTP server for the conversation API
type Server struct {
	conversationManager *ConversationManager
	startTime           time.Time
	port                string
}

// NewServer creates a new HTTP server
func NewServer(engine *analysisengine.Engine, port string) *Server {
	return &Server{
		conversationManager: NewConversationManager(engine),
		startTime:           time.Now(),
		port:                port,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Register handlers
	mux.HandleFunc("/api/v1/conversations", s.handleStartConversation)
	mux.HandleFunc("/api/v1/conversations/", s.handleConversationRoutes)
	mux.HandleFunc("/api/v1/health", s.handleHealth)

	log.Printf("Starting server on port %s", s.port)
	return http.ListenAndServe(":"+s.port, mux)
}

// Stop stops the server and cleanup resources
func (s *Server) Stop() {
	s.conversationManager.Stop()
}

// handleStartConversation handles POST /api/v1/conversations
func (s *Server) handleStartConversation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req api.StartConversationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.ArtifactsDir == "" {
		s.writeError(w, "artifacts_dir is required", http.StatusBadRequest)
		return
	}

	// Set default analysis type
	if req.AnalysisType == "" {
		req.AnalysisType = "test"
	}

	// Start conversation
	ctx := r.Context()
	conversation, initialAnalysis, err := s.conversationManager.StartConversation(ctx, req.ArtifactsDir, req.AnalysisType, req.Config)
	if err != nil {
		s.writeError(w, "Failed to start conversation: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	response := api.StartConversationResponse{
		ConversationID:  conversation.ID,
		InitialAnalysis: initialAnalysis,
		Status:          "completed",
	}

	s.writeJSON(w, response, http.StatusOK)
}

// handleConversationRoutes handles conversation-specific routes
func (s *Server) handleConversationRoutes(w http.ResponseWriter, r *http.Request) {
	// Parse conversation ID from path
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/conversations/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		s.writeError(w, "Conversation ID required", http.StatusBadRequest)
		return
	}

	conversationID := parts[0]

	// Route based on remaining path
	if len(parts) == 1 {
		// GET /api/v1/conversations/{id}
		if r.Method == http.MethodGet {
			s.handleGetConversation(w, r, conversationID)
		} else {
			s.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	} else if len(parts) == 2 && parts[1] == "messages" {
		// POST /api/v1/conversations/{id}/messages
		if r.Method == http.MethodPost {
			s.handleSendMessage(w, r, conversationID)
		} else {
			s.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	} else {
		s.writeError(w, "Invalid path", http.StatusNotFound)
	}
}

// handleGetConversation handles GET /api/v1/conversations/{id}
func (s *Server) handleGetConversation(w http.ResponseWriter, r *http.Request, conversationID string) {
	conversation, err := s.conversationManager.GetConversation(conversationID)
	if err != nil {
		s.writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	info := api.ConversationInfo{
		ConversationID: conversation.ID,
		CreatedAt:      conversation.CreatedAt,
		LastAccessed:   conversation.LastAccessed,
		MessageCount:   conversation.MessageCount,
		Status:         "active",
	}

	s.writeJSON(w, info, http.StatusOK)
}

// handleSendMessage handles POST /api/v1/conversations/{id}/messages
func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request, conversationID string) {
	var req api.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		s.writeError(w, "message is required", http.StatusBadRequest)
		return
	}

	// Send message
	ctx := r.Context()
	response, err := s.conversationManager.SendMessage(ctx, conversationID, req.Message)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			s.writeError(w, err.Error(), http.StatusNotFound)
		} else {
			s.writeError(w, "Failed to send message: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Return response
	msgResponse := api.SendMessageResponse{
		Response: response,
		Status:   "completed",
	}

	s.writeJSON(w, msgResponse, http.StatusOK)
}

// handleHealth handles GET /api/v1/health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	health := api.HealthResponse{
		Status:              "ok",
		Uptime:              time.Since(s.startTime),
		ActiveConversations: s.conversationManager.GetActiveConversationCount(),
	}

	s.writeJSON(w, health, http.StatusOK)
}

// writeJSON writes a JSON response
func (s *Server) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// writeError writes an error response
func (s *Server) writeError(w http.ResponseWriter, message string, statusCode int) {
	errorResponse := api.ErrorResponse{
		Error:  message,
		Status: "error",
		Code:   statusCode,
	}
	s.writeJSON(w, errorResponse, statusCode)
}
