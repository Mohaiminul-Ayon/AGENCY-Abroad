package httpapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db/dbtest"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/tools"
)

const (
	issuer = "https://test.supabase.co/auth/v1"
	owner  = "owner@example.com"
)

type harness struct {
	srv  *httptest.Server
	key  *ecdsa.PrivateKey
	fake *dbtest.Fake
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	fake := dbtest.New()
	h := NewRouter(Deps{
		Tools:   tools.New(fake),
		Keyfunc: func(*jwt.Token) (any, error) { return &key.PublicKey, nil },
		Issuer:  issuer,
		Emails:  []string{owner},
		Origins: []string{"http://localhost:3000"},
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &harness{srv: srv, key: key, fake: fake}
}

func (h *harness) token(t *testing.T, edit func(*supabaseClaims)) string {
	t.Helper()
	c := &supabaseClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "user-1", Issuer: issuer, Audience: jwt.ClaimStrings{"authenticated"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		Email: owner,
	}
	if edit != nil {
		edit(c)
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodES256, c).SignedString(h.key)
	require.NoError(t, err)
	return s
}

func (h *harness) do(t *testing.T, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, h.srv.URL+path, strings.NewReader(body))
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestHealthz(t *testing.T) {
	h := newHarness(t)
	code, body := h.do(t, "GET", "/healthz", "", "")
	assert.Equal(t, 200, code)
	assert.Equal(t, "ok", body["status"])
}

func TestAuth(t *testing.T) {
	h := newHarness(t)
	cases := []struct {
		name  string
		token string
	}{
		{"missing", ""},
		{"garbage", "not-a-jwt"},
		{"expired", h.token(t, func(c *supabaseClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour)) })},
		{"wrong issuer", h.token(t, func(c *supabaseClaims) { c.Issuer = "https://evil.example/auth/v1" })},
		{"wrong audience", h.token(t, func(c *supabaseClaims) { c.Audience = jwt.ClaimStrings{"anon"} })},
		{"no subject", h.token(t, func(c *supabaseClaims) { c.Subject = "" })},
		{"HS256 not allowed", func() string {
			s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "x", Issuer: issuer}).SignedString([]byte("secret"))
			return s
		}()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _ := h.do(t, "GET", "/v1/profile", tc.token, "")
			assert.Equal(t, http.StatusUnauthorized, code)
		})
	}
}

func TestAuthEmailAllowList(t *testing.T) {
	h := newHarness(t)
	cases := []struct {
		name  string
		email string
		want  int
	}{
		{"owner", owner, http.StatusNotFound}, // passes auth; no profile yet
		{"case and spaces ignored", " Owner@Example.COM ", http.StatusNotFound},
		{"other account", "someone@example.com", http.StatusForbidden},
		{"no email claim", "", http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok := h.token(t, func(c *supabaseClaims) { c.Email = tc.email })
			code, body := h.do(t, "GET", "/v1/profile", tok, "")
			assert.Equal(t, tc.want, code)
			if tc.want == http.StatusForbidden {
				assert.Equal(t, "account not allowed", body["error"])
			}
		})
	}
}

func TestProfileFlow(t *testing.T) {
	h := newHarness(t)
	tok := h.token(t, nil)

	code, _ := h.do(t, "GET", "/v1/profile", tok, "")
	assert.Equal(t, 404, code)

	code, body := h.do(t, "PUT", "/v1/profile", tok, `{"language":"en","degree_mode":"phd","nationality":"Bangladesh","hacker":true}`)
	assert.Equal(t, 400, code, "unknown fields rejected")
	assert.Contains(t, body["error"], "unknown field")

	code, _ = h.do(t, "PUT", "/v1/profile", tok, `{"language":"xx","degree_mode":"phd","nationality":"Bangladesh"}`)
	assert.Equal(t, 400, code, "validation error")

	code, body = h.do(t, "PUT", "/v1/profile", tok, `{"language":"en","degree_mode":"both","nationality":"Bangladesh","ielts":7}`)
	require.Equal(t, 200, code)
	assert.Equal(t, "user-1", body["user_id"], "user id comes from the JWT")
	assert.Equal(t, "user", h.fake.Activity[0].Actor)

	code, body = h.do(t, "POST", "/v1/actions/undo", tok, "")
	require.Equal(t, 200, code)
	assert.Equal(t, "update_profile", body["action"])

	code, _ = h.do(t, "GET", "/v1/profile", tok, "")
	assert.Equal(t, 404, code, "undo removed the new profile")

	code, _ = h.do(t, "POST", "/v1/actions/undo", tok, "")
	assert.Equal(t, 404, code, "nothing left to undo")
}
