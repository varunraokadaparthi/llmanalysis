package llm

import (
	"context"

	"google.golang.org/genai"
)

type LLMClient interface {
	Analyze(ctx context.Context, userPrompt string, config *AnalysisConfig) (*AnalysisResult, error)
	// AnalyzeWithContext supports conversation context for client-server mode
	AnalyzeWithContext(ctx context.Context, message string, conversationHistory []*genai.Content, config *AnalysisConfig) (*AnalysisResult, []*genai.Content, error)
}
