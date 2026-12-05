package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/tools"
)

// Deps is everything the router needs.
type Deps struct {
	Tools   *tools.Service
	Keyfunc jwt.Keyfunc
	Issuer  string
	Emails  []string // allowed account emails (lowercased)
	Origins []string
	Log     *slog.Logger
}

// NewRouter wires middleware and routes. Every /v1 route requires a valid Supabase JWT
// whose email is on the allow-list.
func NewRouter(d Deps) http.Handler {
	a := &api{tools: d.Tools, log: d.Log}
	r := chi.NewRouter()
	r.Use(
		middleware.RequestID,
		requestLogger(d.Log),
		middleware.Recoverer,
		cors.Handler(cors.Options{
			AllowedOrigins: d.Origins,
			AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Authorization", "Content-Type"},
			MaxAge:         600,
		}),
		// One global bucket: single-user app, and it cannot be bypassed by spoofed IP headers.
		httprate.LimitBy(120, time.Minute, httprate.Key("*")),
	)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/v1", func(r chi.Router) {
		r.Use(Auth(d.Keyfunc, d.Issuer, d.Emails))
		r.Get("/profile", a.getProfile)
		r.Put("/profile", a.putProfile)
		r.Post("/actions/undo", a.undo)
	})
	return r
}

func requestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			log.InfoContext(r.Context(), "http request",
				"method", r.Method, "path", r.URL.Path, "status", ww.Status(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", middleware.GetReqID(r.Context()))
		})
	}
}
