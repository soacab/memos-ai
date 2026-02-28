package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultAnthropicEndpoint = "https://api.anthropic.com"

// AnthropicService implements the Service interface for Anthropic Claude.
type AnthropicService struct {
	cfg    *Config
	client *http.Client
}

// NewAnthropicService creates a new Anthropic service.
func NewAnthropicService(cfg *Config) *AnthropicService {
	endpoint := cfg.APIEndpoint
	if endpoint == "" {
		endpoint = defaultAnthropicEndpoint
	}
	return &AnthropicService{
		cfg: &Config{
			Provider:            cfg.Provider,
			APIKey:              cfg.APIKey,
			APIEndpoint:         endpoint,
			ChatModel:           cfg.ChatModel,
			EmbeddingModel:      cfg.EmbeddingModel,
			EmbeddingDimensions: cfg.EmbeddingDimensions,
		},
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

func (s *AnthropicService) Name() string { return "anthropic" }

// Complete calls the Anthropic messages API.
func (s *AnthropicService) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	messages := []map[string]string{}
	for _, m := range req.Messages {
		messages = append(messages, map[string]string{"role": m.Role, "content": m.Content})
	}

	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	body := map[string]any{
		"model":      s.cfg.ChatModel,
		"messages":   messages,
		"max_tokens": maxTokens,
	}
	if req.SystemPrompt != "" {
		body["system"] = req.SystemPrompt
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.APIEndpoint+"/v1/messages", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", s.cfg.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic complete: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("anthropic parse: %w", err)
	}
	if len(result.Content) == 0 {
		return nil, fmt.Errorf("anthropic: no content returned")
	}
	return &CompletionResponse{Content: result.Content[0].Text}, nil
}

// Embed uses the OpenAI-compatible embedding endpoint.
// Anthropic doesn't have a native embedding API, so this falls back to
// an OpenAI-compatible endpoint if configured, or returns an error.
func (s *AnthropicService) Embed(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	if s.cfg.EmbeddingModel == "" {
		return nil, fmt.Errorf("anthropic: embedding model not configured, use an OpenAI-compatible embedding endpoint")
	}
	// Use OpenAI-compatible embedding API (e.g., via a proxy or separate service).
	oai := NewOpenAIService(&Config{
		APIKey:              s.cfg.APIKey,
		APIEndpoint:         s.cfg.APIEndpoint,
		EmbeddingModel:      s.cfg.EmbeddingModel,
		EmbeddingDimensions: s.cfg.EmbeddingDimensions,
	})
	return oai.Embed(ctx, req)
}
