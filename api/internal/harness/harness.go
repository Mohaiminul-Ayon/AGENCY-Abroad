// Package harness runs the AI employees of PRD F18: each agent run is an agent_tasks row with
// a visible trail of steps and hard caps; what agents find is a draft fact until the Verifier
// accepts it against a word-for-word quote from the source.
package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/observe"
)

// Store is the part of the database a task needs.
type Store interface {
	InsertAgentTask(ctx context.Context, arg db.InsertAgentTaskParams) (int64, error)
	FinishAgentTask(ctx context.Context, arg db.FinishAgentTaskParams) error
}

// Caps bound one task (PRD F18.2: max pages, tokens, time). Zero means "none allowed".
type Caps struct {
	Pages    int
	LLMCalls int
}

// Step is one entry of a task's trail, shown on the /agents page later.
type Step struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"` // fetch | extract | verify | save | skip
	Target string    `json:"target,omitempty"`
	OK     bool      `json:"ok"`
	Note   string    `json:"note,omitempty"`
}

// Task is one running agent.
type Task struct {
	ID     int64
	store  Store
	caps   Caps
	used   Caps
	steps  []Step
	capped bool
}

// Start records a running task for agent in the job's run (free mode for now).
func Start(ctx context.Context, store Store, agent string, input any, caps Caps) (*Task, error) {
	in, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("marshal %s input: %w", agent, err)
	}
	var runID *int64
	if id, ok := observe.RunID(ctx); ok {
		runID = &id
	}
	id, err := store.InsertAgentTask(ctx, db.InsertAgentTaskParams{RunID: runID, Agent: agent, Mode: "free", Input: in})
	if err != nil {
		return nil, fmt.Errorf("start %s task: %w", agent, err)
	}
	return &Task{ID: id, store: store, caps: caps}, nil
}

// Log appends a step to the trail.
func (t *Task) Log(action, target string, ok bool, note string) {
	t.steps = append(t.steps, Step{At: time.Now().UTC(), Action: action, Target: target, OK: ok, Note: note})
}

// UsePage reserves one page fetch; false (and the task is marked capped) when the cap is hit.
func (t *Task) UsePage() bool { return t.use(&t.used.Pages, t.caps.Pages) }

// UseLLM reserves one model call; false (and the task is marked capped) when the cap is hit.
func (t *Task) UseLLM() bool { return t.use(&t.used.LLMCalls, t.caps.LLMCalls) }

func (t *Task) use(n *int, limit int) bool {
	if *n >= limit {
		t.capped = true
		return false
	}
	*n++
	return true
}

// Steps returns the trail so far.
func (t *Task) Steps() []Step { return t.steps }

// Finish stores the outcome: failed if err, capped if a cap stopped it, else done. Uses a
// fresh context so a cancelled job still records what its agents did.
func (t *Task) Finish(ctx context.Context, err error) error {
	status, errText := "done", (*string)(nil)
	switch {
	case err != nil:
		status, errText = "failed", new(string)
		*errText = err.Error()
	case t.capped:
		status = "capped"
	}
	steps, mErr := json.Marshal(t.steps)
	if mErr != nil {
		return fmt.Errorf("marshal task %d steps: %w", t.ID, mErr)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if fErr := t.store.FinishAgentTask(ctx, db.FinishAgentTaskParams{ID: t.ID, Status: status, Steps: steps, Error: errText}); fErr != nil {
		return fmt.Errorf("finish task %d: %w", t.ID, fErr)
	}
	return nil
}
