// Package observe writes runs and llm_calls rows so nothing fails silently (AGENTS.md rule 23).
package observe

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/llm"
)

// Recorder persists observability rows.
type Recorder struct {
	q   db.Querier
	log *slog.Logger
}

// New builds a Recorder.
func New(q db.Querier, log *slog.Logger) *Recorder { return &Recorder{q: q, log: log} }

// LLMCall implements llm.Observer. Logging failures are reported, never returned:
// a broken log write must not fail the user's request.
func (r *Recorder) LLMCall(ctx context.Context, c llm.Call) {
	var errText *string
	if c.Err != nil {
		s := c.Err.Error()
		errText = &s
	}
	err := r.q.InsertLLMCall(ctx, db.InsertLLMCallParams{
		Provider: c.Provider, Model: c.Model, Task: c.Task,
		TokensIn: int32(c.TokensIn), TokensOut: int32(c.TokensOut), // #nosec G115 -- token counts fit in int32
		LatencyMs: int32(c.Latency.Milliseconds()), // #nosec G115
		CacheHit:  c.CacheHit, Fallback: c.Fallback, Valid: c.Err == nil, Error: errText,
	})
	if err != nil {
		r.log.ErrorContext(ctx, "record llm call", "err", err, "task", c.Task)
	}
}

// RunJob wraps a worker job: it writes a runs row, runs fn, and stores status + stats.
type runIDKey struct{}

// RunID is the runs row of the job running in ctx (set by RunJob), so its agent tasks can point to it.
func RunID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(runIDKey{}).(int64)
	return id, ok
}

func (r *Recorder) RunJob(ctx context.Context, kind string, fn func(ctx context.Context) (map[string]any, error)) error {
	id, err := r.q.StartRun(ctx, kind)
	if err != nil {
		return fmt.Errorf("start %s run: %w", kind, err)
	}
	start := time.Now()
	stats, jobErr := fn(context.WithValue(ctx, runIDKey{}, id))
	if stats == nil {
		stats = map[string]any{}
	}
	stats["duration_ms"] = time.Since(start).Milliseconds()
	statsJSON, err := json.Marshal(stats)
	if err != nil {
		return fmt.Errorf("marshal %s stats: %w", kind, err)
	}

	status, errText := "ok", (*string)(nil)
	if jobErr != nil {
		status, errText = "error", new(string)
		*errText = jobErr.Error()
	}
	// Use a fresh context so a cancelled job still records its outcome.
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := r.q.FinishRun(finishCtx, db.FinishRunParams{ID: id, Status: status, Stats: statsJSON, Error: errText}); err != nil {
		return fmt.Errorf("finish %s run %d: %w", kind, id, err)
	}
	r.log.InfoContext(ctx, "run finished", "kind", kind, "run_id", id, "status", status, "stats", stats)
	if jobErr != nil {
		return fmt.Errorf("%s run %d: %w", kind, id, jobErr)
	}
	return nil
}
