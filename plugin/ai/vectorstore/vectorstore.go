package vectorstore

import "context"

// SearchResult represents a single vector search result.
type SearchResult struct {
	MemoID  int32
	MemoUID string
	Score   float32
	Snippet string
}

// VectorStore is the interface for vector similarity search.
type VectorStore interface {
	// Search finds the top-k most similar memos to the query embedding.
	Search(ctx context.Context, queryEmbedding []float32, creatorID int32, topK int) ([]SearchResult, error)
}
