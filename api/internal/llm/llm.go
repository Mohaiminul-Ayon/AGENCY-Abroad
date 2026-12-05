// Package llm is the only way the app talks to language models (AGENTS.md rule 18):
// a provider interface, retries with backoff, 429 → next provider, cache by input hash,
// and an llm_calls log row for every call.
package llm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Request is one model call.
type Request struct {
	Task   string // short label for logs, e.g. "extract_waiver"
	System string
	Prompt string
	JSON   bool // ask for a JSON object response
}

// Response is the model output plus usage for logging.
type Response struct {
	Text      string
	Provider  string
	Model     string
	TokensIn  int
	TokensOut int
}

// Provider is one model backend (Gemini, Groq, or a fake in tests).
type Provider interface {
	Name() string
	Model() string
	Generate(ctx context.Context, req Request) (Response, error)
}

// StatusError is an HTTP-level failure from a provider.
type StatusError struct {
	Provider string
	Code     int
	Msg      string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s: status %d: %s", e.Provider, e.Code, e.Msg)
}

// Call is what gets written to llm_calls. It never holds prompt or output text (rule 24).
type Call struct {
	Provider, Model, Task string
	TokensIn, TokensOut   int
	Latency               time.Duration
	CacheHit, Fallback    bool
	Err                   error
}

// Observer records calls; observe.Recorder implements it.
type Observer interface {
	LLMCall(ctx context.Context, c Call)
}

// Client tries providers in order with retries and caches successful responses.
type Client struct {
	providers []Provider
	obs       Observer
	retries   int
	backoff   time.Duration

	mu    sync.Mutex
	cache map[string]Response // shortcut: per-process cache; move to a DB table when workers need it across runs
}

// NewClient builds a client. obs may be nil.
func NewClient(obs Observer, providers ...Provider) *Client {
	return &Client{providers: providers, obs: obs, retries: 2, backoff: 500 * time.Millisecond, cache: map[string]Response{}}
}

// ErrNoProvider means no provider is configured.
var ErrNoProvider = errors.New("llm: no provider configured")

// Generate returns a cached response or calls providers in order.
// A 429 moves straight to the next provider; 5xx and network errors retry with backoff.
func (c *Client) Generate(ctx context.Context, req Request) (Response, error) {
	if len(c.providers) == 0 {
		return Response{}, ErrNoProvider
	}
	key := cacheKey(req)
	c.mu.Lock()
	cached, ok := c.cache[key]
	c.mu.Unlock()
	if ok {
		c.record(ctx, Call{Provider: cached.Provider, Model: cached.Model, Task: req.Task, CacheHit: true})
		return cached, nil
	}

	var lastErr error
	for i, p := range c.providers {
		resp, err := c.tryProvider(ctx, p, req, i > 0)
		if err == nil {
			c.mu.Lock()
			c.cache[key] = resp
			c.mu.Unlock()
			return resp, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return Response{}, fmt.Errorf("llm %s: all providers failed: %w", req.Task, lastErr)
}

func (c *Client) tryProvider(ctx context.Context, p Provider, req Request, fallback bool) (Response, error) {
	var err error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Response{}, ctx.Err()
			case <-time.After(c.backoff << (attempt - 1)):
			}
		}
		start := time.Now()
		var resp Response
		resp, err = p.Generate(ctx, req)
		c.record(ctx, Call{
			Provider: p.Name(), Model: p.Model(), Task: req.Task, TokensIn: resp.TokensIn,
			TokensOut: resp.TokensOut, Latency: time.Since(start), Fallback: fallback, Err: err,
		})
		if err == nil {
			return resp, nil
		}
		if !retryable(err) {
			return Response{}, err
		}
	}
	return Response{}, err
}

// retryable: 5xx and transport errors retry; 429 and other 4xx go to the next provider.
func retryable(err error) bool {
	var se *StatusError
	if errors.As(err, &se) {
		return se.Code >= 500
	}
	return !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}

func (c *Client) record(ctx context.Context, call Call) {
	if c.obs != nil {
		c.obs.LLMCall(ctx, call)
	}
}

func cacheKey(r Request) string {
	h := sha256.New()
	for _, s := range []string{r.Task, r.System, r.Prompt, fmt.Sprint(r.JSON)} {
		h.Write([]byte(s))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
