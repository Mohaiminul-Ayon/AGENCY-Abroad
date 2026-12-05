// Command ingest is the daily ingestion worker (feeds, scholarships, waivers). Sources arrive in M3/M8.
// Until then it records an empty run, which also keeps the free Supabase project awake.
package main

import (
	"context"
	"time"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/observe"
)

func main() {
	observe.RunWorker("ingest", 20*time.Minute, func(_ context.Context, _ config.Config, _ *db.Store) (map[string]any, error) {
		return map[string]any{"items": 0}, nil
	})
}
