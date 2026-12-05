package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/MicahParks/keyfunc/v3"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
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
	h := NewRouter(Deps{
		Tools:   tools.New(db.NewStore(pool)),
		Keyfunc: jwks.Keyfunc,
		Issuer:  cfg.SupabaseURL + "/auth/v1",
		Emails:  cfg.AllowedEmails,
		Origins: cfg.AllowedOrigins,
		Log:     log,
	})
	return h, pool.Close, nil
}
