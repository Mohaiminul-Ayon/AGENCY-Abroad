// Package httpapi is the REST layer: router, middleware and thin handlers over internal/tools.
package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type userKey struct{}

// UserID returns the verified Supabase user id set by Auth.
func UserID(ctx context.Context) string {
	id, _ := ctx.Value(userKey{}).(string)
	return id
}

// supabaseClaims is the part of a Supabase access token the API reads.
type supabaseClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
}

// Auth verifies the Supabase access token (asymmetric keys from the project's JWKS),
// rejects accounts whose email is not in allowedEmails (403), and puts the token's
// subject (the user id) in the request context. allowedEmails must be lowercase.
func Auth(keyfunc jwt.Keyfunc, issuer string, allowedEmails []string) func(http.Handler) http.Handler {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"ES256", "RS256"}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience("authenticated"),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	allowed := make(map[string]bool, len(allowedEmails))
	for _, e := range allowedEmails {
		allowed[e] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || raw == "" {
				writeError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			claims := &supabaseClaims{}
			if _, err := parser.ParseWithClaims(raw, claims, keyfunc); err != nil || claims.Subject == "" {
				writeError(w, http.StatusUnauthorized, "invalid token")
				return
			}
			if !allowed[strings.ToLower(strings.TrimSpace(claims.Email))] {
				writeError(w, http.StatusForbidden, "account not allowed")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, claims.Subject)))
		})
	}
}
