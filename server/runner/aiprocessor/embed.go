package aiprocessor

import (
	"context"
	"fmt"

	"github.com/usememos/memos/plugin/ai"
)

// Embed generates a vector embedding for the given memo content.
func Embed(ctx context.Context, svc ai.Service, content string) ([]float32, error) {
	truncated := content
	if len(truncated) > 8000 {
		truncated = truncated[:8000]
	}

	resp, err := svc.Embed(ctx, &ai.EmbeddingRequest{
		Text: truncated,
	})
	if err != nil {
		return nil, fmt.Errorf("embed API call: %w", err)
	}
	return resp.Embedding, nil
}
