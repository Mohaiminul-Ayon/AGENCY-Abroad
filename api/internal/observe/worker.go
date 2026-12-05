package observe

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

// Job is the body of a worker binary.
type Job func(ctx context.Context, cfg config.Config, store *db.Store) (map[string]any, error)

// RunWorker is the shared main() for cmd/ingest, cmd/embed and cmd/eval:
// load config, open the DB, run the job inside a runs row, exit non-zero on failure.
func RunWorker(kind string, timeout time.Duration, job Job) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithTimeout(ctx, timeout)

	code := 0
	if err := runWorker(ctx, log, kind, job); err != nil {
		log.Error("worker failed", "kind", kind, "err", err)
		code = 1
	}
	cancel()
	stop()
	os.Exit(code)
}

func runWorker(ctx context.Context, log *slog.Logger, kind string, job Job) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	store := db.NewStore(pool)
	return New(store, log).RunJob(ctx, kind, func(ctx context.Context) (map[string]any, error) {
		return job(ctx, cfg, store)
	})
}
