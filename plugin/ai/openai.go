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

const defaultOpenAIEndpoint = "https://api.openai.com"

// OpenAIService implements the Service interface for OpenAI-compatible APIs.
type OpenAIService struct {
	cfg    *Config
	client *http.Client
}

// NewOpenAIService creates a new OpenAI service.
func NewOpenAIService(cfg *Config) *OpenAIService {
	endpoint := cfg.APIEndpoint
	if endpoint == "" {
		endpoint = defaultOpenAIEndpoint
	}
	return &OpenAIService{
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

func (s *OpenAIService) Name() string { return "openai" }

// Complete calls the OpenAI chat completions API.
func (s *OpenAIService) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	messages := []map[string]string{}
	if req.SystemPrompt != "" {
		messages = append(messages, map[string]string{"role": "system", "content": req.SystemPrompt})
	}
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
	respBody, err := s.doRequest(ctx, "/v1/chat/completions", body)
	if err != nil {
		return nil, fmt.Errorf("openai complete: %w", err)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("openai complete parse: %w", err)
	}
	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("openai complete: no choices returned")
	}
	return &CompletionResponse{Content: result.Choices[0].Message.Content}, nil
}

// Embed calls the OpenAI embeddings API.
func (s *OpenAIService) Embed(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	body := map[string]any{
		"model": s.cfg.EmbeddingModel,
		"input": req.Text,
	}
	if s.cfg.EmbeddingDimensions > 0 {
		body["dimensions"] = s.cfg.EmbeddingDimensions
	}
	respBody, err := s.doRequest(ctx, "/v1/embeddings", body)
	if err != nil {
		return nil, fmt.Errorf("openai embed: %w", err)
	}

	var result struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("openai embed parse: %w", err)
	}
	if len(result.Data) == 0 {
		return nil, fmt.Errorf("openai embed: no data returned")
	}
	return &EmbeddingResponse{Embedding: result.Data[0].Embedding}, nil
}

func (s *OpenAIService) doRequest(ctx context.Context, path string, body any) ([]byte, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.APIEndpoint+path, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}
