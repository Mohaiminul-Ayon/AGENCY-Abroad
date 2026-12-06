package harness

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

type fakeStore struct {
	inserted db.InsertAgentTaskParams
	finished db.FinishAgentTaskParams
}

func (f *fakeStore) InsertAgentTask(_ context.Context, a db.InsertAgentTaskParams) (int64, error) {
	f.inserted = a
	return 42, nil
}

func (f *fakeStore) FinishAgentTask(_ context.Context, a db.FinishAgentTaskParams) error {
	f.finished = a
	return nil
}

func TestTaskCapsAndFinish(t *testing.T) {
	ctx := context.Background()
	st := &fakeStore{}
	task, err := Start(ctx, st, "scholarship_scout", map[string]int{"sources": 2}, Caps{Pages: 1, LLMCalls: 0})
	require.NoError(t, err)
	assert.Equal(t, int64(42), task.ID)
	assert.Equal(t, "free", st.inserted.Mode)
	assert.JSONEq(t, `{"sources":2}`, string(st.inserted.Input))
	assert.Nil(t, st.inserted.RunID, "no runs row outside a job")

	assert.True(t, task.UsePage())
	assert.False(t, task.UsePage(), "page cap hit")
	assert.False(t, task.UseLLM(), "zero LLM calls allowed")
	task.Log("fetch", "https://x.example.org", true, "")
	require.NoError(t, task.Finish(ctx, nil))
	assert.Equal(t, "capped", st.finished.Status)
	var steps []Step
	require.NoError(t, json.Unmarshal(st.finished.Steps, &steps))
	assert.Len(t, steps, 1)

	failed, err := Start(ctx, st, "verifier", nil, Caps{})
	require.NoError(t, err)
	require.NoError(t, failed.Finish(ctx, errors.New("boom")))
	assert.Equal(t, "failed", st.finished.Status)
	assert.Equal(t, "boom", *st.finished.Error)
}

func TestQuoteOnPage(t *testing.T) {
	page := "Applications close on 4 November 2026 at 12:00 GMT. Citizens of Bangladesh are eligible – apply ‘now’."
	assert.True(t, QuoteOnPage("applications close on 4 November   2026", page))
	assert.True(t, QuoteOnPage("Citizens of Bangladesh are eligible - apply 'now'", page), "nbsp, dashes and quotes unified")
	assert.False(t, QuoteOnPage("Applications close on 5 November 2026", page), "invented sentence")
	assert.False(t, QuoteOnPage("", page))
	assert.False(t, QuoteOnPage("...", page), "only an ellipsis is no quote")
	assert.True(t, QuoteOnPage("Applications close on 4 November 2026 ... Citizens of Bangladesh are eligible", page), "shortened quote, pieces in order")
	assert.True(t, QuoteOnPage("Applications close… are eligible", page), "two-word pieces are fine (list items)")
	assert.False(t, QuoteOnPage("are eligible", page), "but a whole quote needs MinWords words")
	assert.False(t, QuoteOnPage("Bangladesh", page), "one word proves nothing (country drop-downs list every country)")
	assert.False(t, QuoteOnPage("Applications close on 4 November 2026 [...] Bangladesh [...]", page), "a one-word piece is fishing")
	assert.False(t, QuoteOnPage("Citizens of Bangladesh are eligible ... Applications close on 4 November 2026", page), "pieces out of order")
	assert.False(t, QuoteOnPage("Applications close on 4 November 2026 ... citizens of India are eligible", page), "an invented piece")
	long := make([]rune, MaxQuote+1)
	for i := range long {
		long[i] = 'a'
	}
	assert.False(t, QuoteOnPage(string(long), string(long)), "a quote can't be a whole page")
}

func TestDateInQuote(t *testing.T) {
	d := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	for _, q := range []string{"closes 4 November 2026", "4th Nov, 2026", "November 4, 2026", "deadline: 2026-11-04", "Frist: 04.11.2026"} {
		assert.True(t, DateInQuote(d, q), q)
	}
	for _, q := range []string{"closes in November 2026", "4 November", "5 November 2026", "2026-04-11"} {
		assert.False(t, DateInQuote(d, q), q)
	}
	assert.Empty(t, DatesIn("31 February 2026"), "impossible date")
}
