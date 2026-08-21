package provider

import "context"

// PromptRequest represents an AI generation request.
type PromptRequest struct {
	Prompt   string `json:"prompt"`
	Model    string `json:"model"`
	MaxTokens int   `json:"max_tokens,omitempty"`
}

// AIResponse represents the response from an AI provider.
type AIResponse struct {
	Content      string `json:"content"`
	Model        string `json:"model"`
	Provider     string `json:"provider"`
	TokensUsed   int    `json:"tokens_used"`
	FinishReason string `json:"finish_reason"`
}

// AIProvider defines the interface for AI service providers.
// Implementations must be safe for concurrent use.
type AIProvider interface {
	// Generate sends a prompt to the AI provider and returns a response.
	// The context should be used for cancellation and timeout.
	Generate(ctx context.Context, request PromptRequest) (AIResponse, error)

	// Name returns the provider name.
	Name() string
}
