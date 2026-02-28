package vectorstore

import (
	"context"
	"encoding/json"
	"math"
	"sort"

	"github.com/usememos/memos/plugin/ai"
	"github.com/usememos/memos/store"
)

// SQLiteVectorStore implements VectorStore by loading embeddings from
// memo payloads and computing cosine similarity in Go.
// Suitable for personal knowledge bases (< 10K memos).
type SQLiteVectorStore struct {
	Store *store.Store
}

// NewSQLiteVectorStore creates a new SQLite-based vector store.
func NewSQLiteVectorStore(s *store.Store) *SQLiteVectorStore {
	return &SQLiteVectorStore{Store: s}
}

func (vs *SQLiteVectorStore) Search(ctx context.Context, queryEmbedding []float32, creatorID int32, topK int) ([]SearchResult, error) {
	normalState := store.Normal
	memos, err := vs.Store.ListMemos(ctx, &store.FindMemo{
		CreatorID:       &creatorID,
		RowStatus:       &normalState,
		ExcludeComments: true,
	})
	if err != nil {
		return nil, err
	}

	type scored struct {
		memo  *store.Memo
		score float32
	}
	var candidates []scored

	for _, m := range memos {
		aiPayload := extractAiPayload(m)
		if aiPayload == nil || len(aiPayload.Embedding) == 0 {
			continue
		}
		score := cosineSimilarity(queryEmbedding, aiPayload.Embedding)
		candidates = append(candidates, scored{memo: m, score: score})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	if topK > len(candidates) {
		topK = len(candidates)
	}

	results := make([]SearchResult, 0, topK)
	for _, c := range candidates[:topK] {
		snippet := c.memo.Content
		if len(snippet) > 200 {
			snippet = snippet[:200] + "..."
		}
		results = append(results, SearchResult{
			MemoID:  c.memo.ID,
			MemoUID: c.memo.UID,
			Score:   c.score,
			Snippet: snippet,
		})
	}
	return results, nil
}

// extractAiPayload extracts the AI payload from a memo's raw payload JSON.
func extractAiPayload(m *store.Memo) *ai.AiPayload {
	if m.Payload == nil {
		return nil
	}
	if m.AiPayload != nil {
		return m.AiPayload
	}
	return nil
}

// cosineSimilarity computes the cosine similarity between two vectors.
func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	denom := math.Sqrt(normA) * math.Sqrt(normB)
	if denom == 0 {
		return 0
	}
	return float32(dotProduct / denom)
}

// MarshalAiPayload serializes an AiPayload to JSON bytes.
func MarshalAiPayload(p *ai.AiPayload) ([]byte, error) {
	if p == nil {
		return nil, nil
	}
	return json.Marshal(p)
}

// UnmarshalAiPayload deserializes an AiPayload from JSON bytes.
func UnmarshalAiPayload(data []byte) (*ai.AiPayload, error) {
	if len(data) == 0 {
		return nil, nil
	}
	p := &ai.AiPayload{}
	if err := json.Unmarshal(data, p); err != nil {
		return nil, err
	}
	return p, nil
}
