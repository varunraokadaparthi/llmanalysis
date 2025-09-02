package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"llmanalysis/api"
	"llmanalysis/llm"
)

// Client represents an HTTP client for the conversation API
type Client struct {
	serverURL  string
	httpClient *http.Client
}

// NewClient creates a new client
func NewClient(serverURL string) *Client {
	return &Client{
		serverURL: serverURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// StartConversation starts a new analysis conversation
func (c *Client) StartConversation(artifactsDir, analysisType string, config *llm.AnalysisConfig) (string, string, error) {
	req := api.StartConversationRequest{
		ArtifactsDir: artifactsDir,
		AnalysisType: analysisType,
		Config:       config,
	}

	var response api.StartConversationResponse
	if err := c.makeRequest("POST", "/api/v1/conversations", req, &response); err != nil {
		return "", "", err
	}

	if response.Status != "completed" {
		return "", "", fmt.Errorf("failed to start conversation: %s", response.Error)
	}

	return response.ConversationID, response.InitialAnalysis, nil
}

// SendMessage sends a message to an existing conversation
func (c *Client) SendMessage(conversationID, message string) (string, error) {
	req := api.SendMessageRequest{
		Message: message,
	}

	var response api.SendMessageResponse
	url := fmt.Sprintf("/api/v1/conversations/%s/messages", conversationID)
	if err := c.makeRequest("POST", url, req, &response); err != nil {
		return "", err
	}

	if response.Status != "completed" {
		return "", fmt.Errorf("failed to send message: %s", response.Error)
	}

	return response.Response, nil
}

// GetConversationInfo gets information about a conversation
func (c *Client) GetConversationInfo(conversationID string) (*api.ConversationInfo, error) {
	var info api.ConversationInfo
	url := fmt.Sprintf("/api/v1/conversations/%s", conversationID)
	if err := c.makeRequest("GET", url, nil, &info); err != nil {
		return nil, err
	}

	return &info, nil
}

// GetHealth gets server health status
func (c *Client) GetHealth() (*api.HealthResponse, error) {
	var health api.HealthResponse
	if err := c.makeRequest("GET", "/api/v1/health", nil, &health); err != nil {
		return nil, err
	}

	return &health, nil
}

// makeRequest makes an HTTP request and decodes the response
func (c *Client) makeRequest(method, path string, requestBody interface{}, responseBody interface{}) error {
	url := c.serverURL + path

	var body io.Reader
	if requestBody != nil {
		jsonData, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if requestBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Check for error status codes
	if resp.StatusCode >= 400 {
		var errorResp api.ErrorResponse
		if err := json.Unmarshal(respData, &errorResp); err != nil {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respData))
		}
		return fmt.Errorf("API error: %s", errorResp.Error)
	}

	// Decode successful response
	if responseBody != nil {
		if err := json.Unmarshal(respData, responseBody); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}
