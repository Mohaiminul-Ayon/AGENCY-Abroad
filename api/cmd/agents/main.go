// Command agents is the daily harness run in free mode (PRD F18): the Scholarship Scout reads
// curated official pages and the Verifier accepts only facts backed by a quote from the page.
// Needs GEMINI_API_KEY (Groq is the fallback when GROQ_API_KEY is set).
package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/harness/scholarship"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/llm"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/observe"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/homepage"
)

func main() {
	observe.RunWorker("agent", 15*time.Minute, func(ctx context.Context, cfg config.Config, store *db.Store) (map[string]any, error) {
		if cfg.GeminiAPIKey == "" {
			return nil, errors.New("GEMINI_API_KEY is required for free-mode agents")
		}
		gem, err := llm.NewGemini(ctx, cfg.GeminiAPIKey, cfg.GeminiModel)
		if err != nil {
			return nil, err
		}
		providers := []llm.Provider{gem}
		if cfg.GroqAPIKey != "" {
			providers = append(providers, llm.NewGroq(cfg.GroqAPIKey, cfg.GroqModel, ""))
		}
		model := llm.NewClient(observe.New(store, slog.Default()), providers...)

		st, err := scholarship.Run(ctx, store, model, homepage.New(), scholarship.Sources)
		return map[string]any{"scholarship_scout": st}, err
	})
}
