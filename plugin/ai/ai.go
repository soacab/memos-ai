package ai

import (
	"context"
	"fmt"
)

// AIProvider enumerates supported AI providers.
type AIProvider string

const (
	ProviderOpenAI    AIProvider = "OPENAI"
	ProviderAnthropic AIProvider = "ANTHROPIC"
	ProviderLocal     AIProvider = "LOCAL"
)

// Config holds the AI service configuration.
type Config struct {
	Provider           AIProvider
	APIKey             string
	APIEndpoint        string
	ChatModel          string
	EmbeddingModel     string
	EmbeddingDimensions int
}

// CompletionRequest is the input for LLM completion.
type CompletionRequest struct {
	SystemPrompt string
	Messages     []Message
	MaxTokens    int
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionResponse is the output from LLM completion.
type CompletionResponse struct {
	Content string
}

// EmbeddingRequest is the input for embedding generation.
type EmbeddingRequest struct {
	Text string
}

// EmbeddingResponse is the output from embedding generation.
type EmbeddingResponse struct {
	Embedding []float32
}

// Service is the interface for AI providers.
type Service interface {
	// Complete performs an LLM chat completion.
	Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error)
	// Embed generates a vector embedding for the given text.
	Embed(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error)
	// Name returns the provider name.
	Name() string
}

// NewService creates an AI service from the given config.
func NewService(cfg *Config) (Service, error) {
	switch cfg.Provider {
	case ProviderOpenAI:
		return NewOpenAIService(cfg), nil
	case ProviderAnthropic:
		return NewAnthropicService(cfg), nil
	case ProviderLocal:
		return NewLocalService(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s", cfg.Provider)
	}
}

// AiPayload holds AI-generated data stored in memo payload JSON.
type AiPayload struct {
	Summary       string    `json:"summary,omitempty"`
	SuggestedTags []string  `json:"suggestedTags,omitempty"`
	Embedding     []float32 `json:"embedding,omitempty"`
	AiProcessedTs int64     `json:"aiProcessedTs,omitempty"`
	ModelID       string    `json:"modelId,omitempty"`
}

// InstanceAISetting holds AI configuration for the instance.
type InstanceAISetting struct {
	Enabled            bool   `json:"enabled,omitempty"`
	AutoSummaryEnabled bool   `json:"autoSummaryEnabled,omitempty"`
	AutoTagsEnabled    bool   `json:"autoTagsEnabled,omitempty"`
	RAGEnabled         bool   `json:"ragEnabled,omitempty"`
	Provider           string `json:"provider,omitempty"`
	APIKey             string `json:"apiKey,omitempty"`
	APIEndpoint        string `json:"apiEndpoint,omitempty"`
	ChatModel          string `json:"chatModel,omitempty"`
	EmbeddingModel     string `json:"embeddingModel,omitempty"`
	EmbeddingDimensions int   `json:"embeddingDimensions,omitempty"`
	MaxContextMemos    int    `json:"maxContextMemos,omitempty"`
}
