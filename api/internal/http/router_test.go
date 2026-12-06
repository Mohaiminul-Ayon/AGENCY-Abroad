package httpapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"fmt"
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

const issuer = "https://test.supabase.co/auth/v1"

// profileBody is a valid PUT /v1/profile body; extra is spliced in as more JSON fields.
func profileBody(mode, extra string) string {
	b := fmt.Sprintf(`{"language":"en","countries":["DE"],"department":"CSE","degree_mode":%q,"intake":"fall %d","nationality":"Bangladesh","papers":"unknown"`,
		mode, time.Now().Year()+1)
	if extra != "" {
		b += "," + extra
	}
	return b + "}"
}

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
		Origins: []string{"http://localhost:3000"},
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &harness{srv: srv, key: key, fake: fake}
}

func (h *harness) token(t *testing.T, edit func(*jwt.RegisteredClaims)) string {
	t.Helper()
	c := &jwt.RegisteredClaims{
		Subject: "user-1", Issuer: issuer, Audience: jwt.ClaimStrings{"authenticated"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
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
		{"expired", h.token(t, func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour)) })},
		{"wrong issuer", h.token(t, func(c *jwt.RegisteredClaims) { c.Issuer = "https://evil.example/auth/v1" })},
		{"wrong audience", h.token(t, func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"anon"} })},
		{"no subject", h.token(t, func(c *jwt.RegisteredClaims) { c.Subject = "" })},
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

func TestUsersAreIsolated(t *testing.T) {
	h := newHarness(t)
	alice := h.token(t, func(c *jwt.RegisteredClaims) { c.Subject = "alice" })
	bob := h.token(t, func(c *jwt.RegisteredClaims) { c.Subject = "bob" })

	code, _ := h.do(t, "PUT", "/v1/profile", alice, profileBody("phd", ""))
	require.Equal(t, 200, code)

	code, _ = h.do(t, "GET", "/v1/profile", bob, "")
	assert.Equal(t, 404, code, "bob can't see alice's profile")
	code, _ = h.do(t, "POST", "/v1/actions/undo", bob, "")
	assert.Equal(t, 404, code, "bob can't undo alice's change")
	code, _ = h.do(t, "GET", "/v1/profile", alice, "")
	assert.Equal(t, 200, code, "alice's profile is untouched")
}

func TestRateLimitIsPerUser(t *testing.T) {
	h := newHarness(t)
	busy := h.token(t, func(c *jwt.RegisteredClaims) { c.Subject = "busy" })
	for range 120 {
		h.do(t, "GET", "/v1/profile", busy, "")
	}
	code, _ := h.do(t, "GET", "/v1/profile", busy, "")
	assert.Equal(t, http.StatusTooManyRequests, code)

	other := h.token(t, func(c *jwt.RegisteredClaims) { c.Subject = "other" })
	code, _ = h.do(t, "GET", "/v1/profile", other, "")
	assert.Equal(t, 404, code, "another user still gets through")
}

func TestProfileFlow(t *testing.T) {
	h := newHarness(t)
	tok := h.token(t, nil)

	code, _ := h.do(t, "GET", "/v1/profile", tok, "")
	assert.Equal(t, 404, code)

	code, body := h.do(t, "PUT", "/v1/profile", tok, profileBody("phd", `"hacker":true`))
	assert.Equal(t, 400, code, "unknown fields rejected")
	assert.Contains(t, body["error"], "unknown field")

	code, _ = h.do(t, "PUT", "/v1/profile", tok, strings.Replace(profileBody("phd", ""), `"en"`, `"xx"`, 1))
	assert.Equal(t, 400, code, "validation error")

	code, body = h.do(t, "PUT", "/v1/profile", tok, profileBody("both", `"ielts":7`))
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

func TestModeEndpoint(t *testing.T) {
	h := newHarness(t)
	tok := h.token(t, nil)

	code, _ := h.do(t, "PUT", "/v1/profile/mode", tok, `{"mode":"ms"}`)
	assert.Equal(t, 404, code, "no profile yet")

	code, _ = h.do(t, "PUT", "/v1/profile", tok, profileBody("both", ""))
	require.Equal(t, 200, code)

	code, _ = h.do(t, "PUT", "/v1/profile/mode", tok, `{"mode":"ms","extra":1}`)
	assert.Equal(t, 400, code, "unknown fields rejected")

	code, body := h.do(t, "PUT", "/v1/profile/mode", tok, `{"mode":"ms"}`)
	require.Equal(t, 200, code)
	assert.Equal(t, "ms", body["active_mode"])

	code, body = h.do(t, "POST", "/v1/actions/undo", tok, "")
	require.Equal(t, 200, code)
	assert.Equal(t, "set_mode", body["action"])
}

func TestProfessorEndpoints(t *testing.T) {
	h := newHarness(t)
	tok := h.token(t, nil)

	code, body := h.do(t, "POST", "/v1/professors/refresh", tok, "")
	assert.Equal(t, http.StatusServiceUnavailable, code, "no embedding provider in this harness")
	assert.Contains(t, body["error"], "not configured")

	code, _ = h.do(t, "GET", "/v1/professors", tok, "")
	assert.Equal(t, 404, code, "no profile yet")

	code, _ = h.do(t, "PUT", "/v1/profile", tok, profileBody("phd", ""))
	require.Equal(t, 200, code)
	code, body = h.do(t, "GET", "/v1/professors?country=de&limit=5", tok, "")
	require.Equal(t, 200, code)
	assert.Equal(t, true, body["needs_refresh"])
	assert.Equal(t, []any{}, body["items"])

	code, _ = h.do(t, "GET", "/v1/professors?limit=abc", tok, "")
	assert.Equal(t, 400, code)
	code, _ = h.do(t, "PUT", "/v1/professors/A1/vote", tok, `{"kind":"up","x":1}`)
	assert.Equal(t, 400, code, "strict body")
	code, _ = h.do(t, "PUT", "/v1/professors/A1/vote", tok, `{"kind":"up"}`)
	assert.Equal(t, 404, code, "unknown professor")
}
