// Package handler is the Vercel Go runtime entrypoint: Vercel calls Handler for every
// request (vercel.json rewrites all paths here). The router is built once per instance.
package handler

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/config"
	httpapi "github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/http"
)

var (
	once    sync.Once
	router  http.Handler
	initErr error
)

// Handler serves every request.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
		cfg, err := config.Load()
		if err != nil {
			initErr = err
			return
		}
		router, _, initErr = httpapi.Build(context.Background(), cfg, log)
		if initErr != nil {
			log.Error("init failed", "err", initErr)
		}
	})
	if initErr != nil {
		http.Error(w, `{"error":"server misconfigured"}`, http.StatusInternalServerError)
		return
	}
	router.ServeHTTP(w, r)
}
