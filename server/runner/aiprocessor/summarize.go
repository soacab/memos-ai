package aiprocessor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/usememos/memos/plugin/ai"
)

const summarizePrompt = `You are a note-taking assistant. Given the following memo content, generate:
1. A concise summary (1-2 sentences, max 200 characters)
2. Up to 5 relevant tags (single words or short phrases, no # prefix)

Respond in JSON format only:
{"summary": "...", "tags": ["tag1", "tag2"]}

Memo content:
%s`

type summarizeResult struct {
	Summary string   `json:"summary"`
	Tags    []string `json:"tags"`
}

// Summarize calls the LLM to generate a summary and suggested tags.
func Summarize(ctx context.Context, svc ai.Service, content string, cfg *ai.InstanceAISetting) (string, []string, error) {
	truncated := content
	if len(truncated) > 4000 {
		truncated = truncated[:4000] + "..."
	}

	resp, err := svc.Complete(ctx, &ai.CompletionRequest{
		Messages: []ai.Message{
			{Role: "user", Content: fmt.Sprintf(summarizePrompt, truncated)},
		},
		MaxTokens: 256,
	})
	if err != nil {
		return "", nil, fmt.Errorf("summarize LLM call: %w", err)
	}

	var result summarizeResult
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		// Try to extract from markdown code block.
		cleaned := extractJSON(resp.Content)
		if err2 := json.Unmarshal([]byte(cleaned), &result); err2 != nil {
			return "", nil, fmt.Errorf("summarize parse: %w (raw: %s)", err, resp.Content)
		}
	}

	return result.Summary, result.Tags, nil
}

// extractJSON tries to extract a JSON object from a string that may contain markdown.
func extractJSON(s string) string {
	start := -1
	for i, c := range s {
		if c == '{' {
			start = i
			break
		}
	}
	if start == -1 {
		return s
	}
	end := -1
	for i := len(s) - 1; i >= start; i-- {
		if s[i] == '}' {
			end = i + 1
			break
		}
	}
	if end == -1 {
		return s
	}
	return s[start:end]
}
