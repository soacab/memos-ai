package ai

import (
	"context"
	"net/http"
	"time"
)

const defaultLocalEndpoint = "http://localhost:11434"

// LocalService implements the Service interface for Ollama-compatible local models.
type LocalService struct {
	oai *OpenAIService
}

// NewLocalService creates a new local (Ollama) service.
// Ollama exposes an OpenAI-compatible API at /v1/*.
func NewLocalService(cfg *Config) *LocalService {
	endpoint := cfg.APIEndpoint
	if endpoint == "" {
		endpoint = defaultLocalEndpoint
	}
	oai := &OpenAIService{
		cfg: &Config{
			Provider:            cfg.Provider,
			APIKey:              cfg.APIKey,
			APIEndpoint:         endpoint,
			ChatModel:           cfg.ChatModel,
			EmbeddingModel:      cfg.EmbeddingModel,
			EmbeddingDimensions: cfg.EmbeddingDimensions,
		},
		client: &http.Client{Timeout: 120 * time.Second},
	}
	return &LocalService{oai: oai}
}

func (s *LocalService) Name() string { return "local" }

func (s *LocalService) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	return s.oai.Complete(ctx, req)
}

func (s *LocalService) Embed(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	return s.oai.Embed(ctx, req)
}
