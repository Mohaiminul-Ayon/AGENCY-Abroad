package observe

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

type fakeRuns struct {
	db.Querier
	finished db.FinishRunParams
}

func (f *fakeRuns) StartRun(context.Context, string) (int64, error) { return 7, nil }
func (f *fakeRuns) FinishRun(_ context.Context, p db.FinishRunParams) error {
	f.finished = p
	return nil
}

func TestRunJob(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("ok", func(t *testing.T) {
		f := &fakeRuns{}
		err := New(f, log).RunJob(context.Background(), "ingest", func(ctx context.Context) (map[string]any, error) {
			id, ok := RunID(ctx)
			assert.True(t, ok)
			assert.Equal(t, int64(7), id, "the job sees its runs row")
			return map[string]any{"new": 3}, nil
		})
		require.NoError(t, err)
		_, ok := RunID(context.Background())
		assert.False(t, ok)
		assert.Equal(t, "ok", f.finished.Status)
		assert.Contains(t, string(f.finished.Stats), `"new":3`)
		assert.Nil(t, f.finished.Error)
	})

	t.Run("error is stored and returned", func(t *testing.T) {
		f := &fakeRuns{}
		err := New(f, log).RunJob(context.Background(), "ingest", func(context.Context) (map[string]any, error) {
			return nil, errors.New("source down")
		})
		require.ErrorContains(t, err, "source down")
		assert.Equal(t, "error", f.finished.Status)
		require.NotNil(t, f.finished.Error)
		assert.Equal(t, "source down", *f.finished.Error)
	})
}
