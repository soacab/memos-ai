package v1

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/usememos/memos/plugin/ai"
	v1pb "github.com/usememos/memos/proto/gen/api/v1"
	"github.com/usememos/memos/server/runner/aiprocessor"
	"github.com/usememos/memos/store"
)

const ragSystemPrompt = `You are a helpful assistant that answers questions based on the user's personal notes (memos).
Use the following memos as context to answer the question. If the answer cannot be found in the memos, say so.
Always cite which memo(s) you used by referencing their name.

Context memos:
%s`

// Chat performs a RAG-based conversation using the user's memos.
func (s *APIV1Service) Chat(ctx context.Context, req *v1pb.ChatRequest) (*v1pb.ChatResponse, error) {
	user, err := s.fetchCurrentUser(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get user")
	}
	if user == nil {
		return nil, status.Errorf(codes.Unauthenticated, "user not authenticated")
	}
	if s.AIService == nil {
		return nil, status.Errorf(codes.FailedPrecondition, "AI service not configured")
	}
	if s.VectorStore == nil {
		return nil, status.Errorf(codes.FailedPrecondition, "vector store not configured")
	}

	aiSetting, err := s.Store.GetInstanceAISetting(ctx)
	if err != nil || !aiSetting.Enabled || !aiSetting.RAGEnabled {
		return nil, status.Errorf(codes.FailedPrecondition, "RAG is not enabled")
	}

	// 1. Embed the user's question.
	embedResp, err := s.AIService.Embed(ctx, &ai.EmbeddingRequest{Text: req.Message})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to embed question: %v", err)
	}

	// 2. Search for similar memos.
	topK := aiSetting.MaxContextMemos
	if topK <= 0 {
		topK = 5
	}
	results, err := s.VectorStore.Search(ctx, embedResp.Embedding, user.ID, topK)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to search memos: %v", err)
	}

	// 3. Build context from retrieved memos.
	var contextBuilder strings.Builder
	sources := make([]*v1pb.SourceReference, 0, len(results))
	for i, r := range results {
		memoName := fmt.Sprintf("memos/%s", r.MemoUID)
		contextBuilder.WriteString(fmt.Sprintf("[Memo %d: %s]\n%s\n\n", i+1, memoName, r.Snippet))
		sources = append(sources, &v1pb.SourceReference{
			Name:    memoName,
			Snippet: r.Snippet,
			Score:   r.Score,
		})
	}

	// 4. Build messages with history.
	systemPrompt := fmt.Sprintf(ragSystemPrompt, contextBuilder.String())
	messages := []ai.Message{}
	for _, h := range req.History {
		messages = append(messages, ai.Message{Role: h.Role, Content: h.Content})
	}
	messages = append(messages, ai.Message{Role: "user", Content: req.Message})

	// 5. Call LLM.
	completionResp, err := s.AIService.Complete(ctx, &ai.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     messages,
		MaxTokens:    2048,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate answer: %v", err)
	}

	return &v1pb.ChatResponse{
		Answer:  completionResp.Content,
		Sources: sources,
	}, nil
}

// RegenerateMemoAI regenerates AI summary, tags, and embedding for a memo.
func (s *APIV1Service) RegenerateMemoAI(ctx context.Context, req *v1pb.RegenerateMemoAIRequest) (*v1pb.RegenerateMemoAIResponse, error) {
	user, err := s.fetchCurrentUser(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get user")
	}
	if user == nil {
		return nil, status.Errorf(codes.Unauthenticated, "user not authenticated")
	}
	if s.AIService == nil {
		return nil, status.Errorf(codes.FailedPrecondition, "AI service not configured")
	}

	memoUID, err := ExtractMemoUIDFromName(req.Name)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid memo name: %v", err)
	}

	memo, err := s.Store.GetMemo(ctx, &store.FindMemo{UID: &memoUID})
	if err != nil || memo == nil {
		return nil, status.Errorf(codes.NotFound, "memo not found")
	}
	if memo.CreatorID != user.ID && !isSuperUser(user) {
		return nil, status.Errorf(codes.PermissionDenied, "permission denied")
	}

	aiSetting, err := s.Store.GetInstanceAISetting(ctx)
	if err != nil || !aiSetting.Enabled {
		return nil, status.Errorf(codes.FailedPrecondition, "AI is not enabled")
	}

	// Generate summary + tags.
	summary, tags, err := aiprocessor.Summarize(ctx, s.AIService, memo.Content, aiSetting)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to summarize: %v", err)
	}

	// Generate embedding.
	embedding, err := aiprocessor.Embed(ctx, s.AIService, memo.Content)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to embed: %v", err)
	}

	aiPayload := &ai.AiPayload{
		Summary:       summary,
		SuggestedTags: tags,
		Embedding:     embedding,
		AiProcessedTs: time.Now().Unix(),
		ModelID:       aiSetting.ChatModel,
	}

	if err := s.Store.UpdateMemo(ctx, &store.UpdateMemo{
		ID:        memo.ID,
		AiPayload: aiPayload,
	}); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update memo: %v", err)
	}

	return &v1pb.RegenerateMemoAIResponse{
		Summary:       summary,
		SuggestedTags: tags,
	}, nil
}
