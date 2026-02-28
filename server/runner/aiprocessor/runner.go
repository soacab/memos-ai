package aiprocessor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/usememos/memos/plugin/ai"
	"github.com/usememos/memos/store"
)

const (
	queueSize       = 256
	processInterval = 2 * time.Second
)

// Runner is the background AI processor that handles memo summarization and embedding.
type Runner struct {
	Store     *store.Store
	AIService ai.Service
	Config    *ai.InstanceAISetting

	queue chan int32
	mu    sync.Mutex
}

// NewRunner creates a new AI processor runner.
func NewRunner(s *store.Store, aiService ai.Service, cfg *ai.InstanceAISetting) *Runner {
	return &Runner{
		Store:     s,
		AIService: aiService,
		Config:    cfg,
		queue:     make(chan int32, queueSize),
	}
}

// Enqueue adds a memo ID to the processing queue.
func (r *Runner) Enqueue(memoID int32) {
	select {
	case r.queue <- memoID:
	default:
		slog.Warn("AI processor queue full, dropping memo", "memoID", memoID)
	}
}

// Run starts the background processing loop.
func (r *Runner) Run(ctx context.Context) {
	for {
		select {
		case memoID := <-r.queue:
			r.processMemo(ctx, memoID)
		case <-ctx.Done():
			return
		}
	}
}

// PLACEHOLDER_RUNNER_METHODS

// RunOnce backfills AI data for unprocessed memos.
func (r *Runner) RunOnce(ctx context.Context) {
	const batchSize = 50
	offset := 0
	for {
		limit := batchSize
		normalStatus := store.Normal
		memos, err := r.Store.ListMemos(ctx, &store.FindMemo{
			RowStatus:       &normalStatus,
			ExcludeComments: true,
			Limit:           &limit,
			Offset:          &offset,
		})
		if err != nil {
			slog.Error("AI backfill: failed to list memos", "error", err)
			return
		}
		if len(memos) == 0 {
			break
		}
		for _, m := range memos {
			if m.AiPayload == nil || m.AiPayload.AiProcessedTs == 0 {
				r.processMemo(ctx, m.ID)
			}
		}
		offset += len(memos)
	}
}

// PLACEHOLDER_PROCESS_MEMO

func (r *Runner) processMemo(ctx context.Context, memoID int32) {
	memo, err := r.Store.GetMemo(ctx, &store.FindMemo{ID: &memoID})
	if err != nil || memo == nil {
		slog.Error("AI processor: failed to get memo", "memoID", memoID, "error", err)
		return
	}
	if memo.Content == "" {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	aiPayload := &ai.AiPayload{AiProcessedTs: time.Now().Unix()}
	if memo.AiPayload != nil {
		*aiPayload = *memo.AiPayload
		aiPayload.AiProcessedTs = time.Now().Unix()
	}

	var wg sync.WaitGroup
	var summaryErr, embedErr error

	if r.Config.AutoSummaryEnabled || r.Config.AutoTagsEnabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, t, err := Summarize(ctx, r.AIService, memo.Content, r.Config)
			if err != nil {
				summaryErr = err
				return
			}
			if r.Config.AutoSummaryEnabled {
				aiPayload.Summary = s
			}
			if r.Config.AutoTagsEnabled {
				aiPayload.SuggestedTags = t
			}
			aiPayload.ModelID = r.Config.ChatModel
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		emb, err := Embed(ctx, r.AIService, memo.Content)
		if err != nil {
			embedErr = err
			return
		}
		aiPayload.Embedding = emb
	}()

	wg.Wait()

	if summaryErr != nil {
		slog.Warn("AI summarize failed", "memoID", memoID, "error", summaryErr)
	}
	if embedErr != nil {
		slog.Warn("AI embed failed", "memoID", memoID, "error", embedErr)
	}

	if err := r.Store.UpdateMemo(ctx, &store.UpdateMemo{
		ID:        memoID,
		AiPayload: aiPayload,
	}); err != nil {
		slog.Error("AI processor: update failed", "memoID", memoID, "error", err)
	}
}
