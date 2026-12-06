package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/MicahParks/keyfunc/v3"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/llm"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/observe"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/homepage"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/openalex"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/orcid"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/tools"
)

// Build wires config → DB pool → JWKS → tools → router. Shared by cmd/server and
// the Vercel entrypoint. ctx must live as long as the process (JWKS refresh uses it).
func Build(ctx context.Context, cfg config.Config, log *slog.Logger) (http.Handler, func(), error) {
	if err := cfg.RequireServer(); err != nil {
		return nil, nil, err
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.SupabaseURL + "/auth/v1/.well-known/jwks.json"})
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("load supabase jwks: %w", err)
	}
	store := db.NewStore(pool)
	svc := tools.New(store)
	// Professor matching needs Gemini embeddings; without a key the API runs and those routes return 503.
	if cfg.GeminiAPIKey != "" {
		rec := observe.New(store, log)
		gem, err := llm.NewGeminiEmbedder(ctx, cfg.GeminiAPIKey, cfg.EmbedModel)
		if err != nil {
			pool.Close()
			return nil, nil, err
		}
		svc.WithMatching(openalex.New(cfg.OpenAlexAPIKey), llm.NewEmbedder(rec, gem), rec)
		svc.WithContacts(orcid.New(), homepage.New())
	} else {
		log.Warn("GEMINI_API_KEY not set: professor matching disabled")
	}
	h := NewRouter(Deps{
		Tools:   svc,
		Keyfunc: jwks.Keyfunc,
		Issuer:  cfg.SupabaseURL + "/auth/v1",
		Origins: cfg.AllowedOrigins,
		Log:     log,
	})
	return h, pool.Close, nil
}
