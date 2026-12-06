// Command profseed is the weekly CSE faculty sync (PRD F17.5): it downloads the CSRankings CSVs,
// keeps faculty with recent top-venue papers, and replaces the csrankings_faculty snapshot.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/observe"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/csrankings"
)

const (
	recentYears = 5
	batchSize   = 2000
	// A healthy snapshot has ~16k rows; far fewer means a broken download, so nothing is deleted.
	minExpected = 5000
)

func main() {
	observe.RunWorker("ingest", 15*time.Minute, func(ctx context.Context, _ config.Config, store *db.Store) (map[string]any, error) {
		return seed(ctx, store, csrankings.BaseURL, time.Now())
	})
}

func seed(ctx context.Context, store *db.Store, base string, now time.Time) (map[string]any, error) {
	files := map[string]io.ReadCloser{}
	defer func() {
		for _, f := range files {
			_ = f.Close()
		}
	}()
	hc := csrankings.HTTPClient()
	for _, name := range []string{"csrankings.csv", "institutions.csv", "generated-author-info.csv"} {
		body, err := csrankings.Download(ctx, hc, base, name)
		if err != nil {
			return nil, err
		}
		files[name] = body
	}
	faculty, st, err := csrankings.Parse(files["csrankings.csv"], files["institutions.csv"], files["generated-author-info.csv"], now.Year()-recentYears)
	if err != nil {
		return nil, fmt.Errorf("parse csrankings: %w", err)
	}
	stats := map[string]any{"source": "csrankings", "faculty": st.Faculty, "kept": st.Kept, "no_country": st.NoCountry, "no_recent_pub": st.NoRecentPub}
	if len(faculty) < minExpected {
		return stats, fmt.Errorf("csrankings: only %d faculty parsed, want ≥ %d; snapshot left unchanged", len(faculty), minExpected)
	}

	var deleted int64
	err = store.InTx(ctx, func(q db.Querier) error {
		for i := 0; i < len(faculty); i += batchSize {
			rows, err := json.Marshal(faculty[i:min(i+batchSize, len(faculty))])
			if err != nil {
				return fmt.Errorf("marshal faculty batch %d: %w", i, err)
			}
			if err := q.UpsertCSRankingsFaculty(ctx, rows); err != nil {
				return fmt.Errorf("upsert faculty batch %d: %w", i, err)
			}
		}
		// Rows not seen in this snapshot left CSRankings (moved, retired, removed).
		if deleted, err = q.DeleteStaleCSRankingsFaculty(ctx); err != nil {
			return fmt.Errorf("delete stale faculty: %w", err)
		}
		return nil
	})
	stats["deleted"] = deleted
	return stats, err
}
