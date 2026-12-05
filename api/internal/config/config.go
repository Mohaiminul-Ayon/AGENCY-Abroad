// Package config loads typed configuration from environment variables.
package config

import (
	"errors"
	"os"
	"strings"
)

// Config holds every setting the API and workers read from the environment.
type Config struct {
	Env            string   // "development" or "production"
	Port           string   // HTTP port for cmd/server
	DatabaseURL    string   // Supabase Postgres connection string (server role)
	SupabaseURL    string   // https://<ref>.supabase.co, used for JWT issuer + JWKS
	AllowedOrigins []string // CORS origins for the web app
	AllowedEmails  []string // the only account emails the API accepts (lowercased)
	GeminiAPIKey   string
	GeminiModel    string
	GroqAPIKey     string
	GroqModel      string
}

// Load reads the environment. Only DATABASE_URL is required for every binary;
// callers check the fields they need beyond that (see RequireServer).
func Load() (Config, error) {
	c := Config{
		Env:            get("APP_ENV", "development"),
		Port:           get("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		SupabaseURL:    strings.TrimRight(os.Getenv("SUPABASE_URL"), "/"),
		AllowedOrigins: splitList(get("ALLOWED_ORIGINS", "http://localhost:3000")),
		AllowedEmails:  splitList(strings.ToLower(os.Getenv("ALLOWED_EMAILS"))),
		GeminiAPIKey:   os.Getenv("GEMINI_API_KEY"),
		GeminiModel:    get("GEMINI_MODEL", "gemini-2.5-flash"),
		GroqAPIKey:     os.Getenv("GROQ_API_KEY"),
		GroqModel:      get("GROQ_MODEL", "llama-3.3-70b-versatile"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("config: DATABASE_URL is required")
	}
	return c, nil
}

// RequireServer checks the extra settings the HTTP API needs.
func (c Config) RequireServer() error {
	if c.SupabaseURL == "" {
		return errors.New("config: SUPABASE_URL is required for the API server")
	}
	// Fail closed: an empty allow-list would let any Supabase account in.
	if len(c.AllowedEmails) == 0 {
		return errors.New("config: ALLOWED_EMAILS is required for the API server")
	}
	return nil
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
