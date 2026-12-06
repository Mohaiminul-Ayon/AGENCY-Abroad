package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recorder struct {
	mu    sync.Mutex
	calls []Call
}

func (r *recorder) LLMCall(_ context.Context, c Call) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, c)
}

func newTestClient(obs Observer, ps ...Provider) *Client {
	c := NewClient(obs, ps...)
	c.backoff = 0
	return c
}

func TestClientGenerate(t *testing.T) {
	ctx := context.Background()
	req := Request{Task: "t", Prompt: "hi"}

	t.Run("429 falls back to next provider", func(t *testing.T) {
		rec := &recorder{}
		a := &Fake{ProviderName: "a", Errs: []error{&StatusError{Code: 429}}}
		b := &Fake{ProviderName: "b", Text: "from b"}
		resp, err := newTestClient(rec, a, b).Generate(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, "from b", resp.Text)
		assert.Equal(t, 1, a.Calls, "429 is not retried on the same provider")
		require.Len(t, rec.calls, 2)
		assert.True(t, rec.calls[1].Fallback)
	})

	t.Run("5xx retries then succeeds", func(t *testing.T) {
		a := &Fake{ProviderName: "a", Text: "ok", Errs: []error{&StatusError{Code: 503}, errors.New("conn reset")}}
		resp, err := newTestClient(nil, a).Generate(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, "ok", resp.Text)
		assert.Equal(t, 3, a.Calls)
	})

	t.Run("cache hit skips providers", func(t *testing.T) {
		rec := &recorder{}
		a := &Fake{ProviderName: "a", Text: "ok"}
		c := newTestClient(rec, a)
		_, err := c.Generate(ctx, req)
		require.NoError(t, err)
		_, err = c.Generate(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, 1, a.Calls)
		assert.True(t, rec.calls[1].CacheHit)
	})

	t.Run("all providers fail", func(t *testing.T) {
		a := &Fake{ProviderName: "a", Errs: []error{&StatusError{Code: 400}}}
		_, err := newTestClient(nil, a).Generate(ctx, req)
		require.Error(t, err)
	})

	t.Run("no providers", func(t *testing.T) {
		_, err := newTestClient(nil).Generate(ctx, req)
		require.ErrorIs(t, err, ErrNoProvider)
	})
}

func TestGroq(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer k", r.Header.Get("Authorization"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		if got["model"] == "limited" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"a\":1}"}}],"usage":{"prompt_tokens":7,"completion_tokens":3}}`))
	}))
	defer srv.Close()

	resp, err := NewGroq("k", "m", srv.URL).Generate(context.Background(), Request{System: "s", Prompt: "p", JSON: true})
	require.NoError(t, err)
	assert.Equal(t, `{"a":1}`, resp.Text)
	assert.Equal(t, 7, resp.TokensIn)
	assert.Equal(t, map[string]any{"type": "json_object"}, got["response_format"])

	_, err = NewGroq("k", "limited", srv.URL).Generate(context.Background(), Request{})
	var se *StatusError
	require.ErrorAs(t, err, &se)
	assert.Equal(t, 429, se.Code)
}

type countObs struct{ calls []Call }

func (o *countObs) LLMCall(_ context.Context, c Call) { o.calls = append(o.calls, c) }

func TestEmbedderBatchesCachesAndLogs(t *testing.T) {
	fake := &FakeEmbedder{}
	obs := &countObs{}
	e := NewEmbedder(obs, fake)
	e.batch = 2

	vecs, err := e.Embed(context.Background(), "embed_test", []string{"a", "b", "c"})
	require.NoError(t, err)
	require.Len(t, vecs, 3)
	assert.Len(t, vecs[0], EmbedDims)
	assert.Equal(t, 2, fake.Calls, "3 texts in batches of 2")

	again, err := e.Embed(context.Background(), "embed_test", []string{"c", "a"})
	require.NoError(t, err)
	assert.Equal(t, vecs[2], again[0])
	assert.Equal(t, 2, fake.Calls, "all cached, no new provider call")
	assert.True(t, obs.calls[len(obs.calls)-1].CacheHit)
}

func TestEmbedderRetriesServerErrorsOnly(t *testing.T) {
	fake := &FakeEmbedder{Err: &StatusError{Provider: "fake", Code: 400, Msg: "bad"}}
	e := NewEmbedder(nil, fake)
	e.backoff = 0
	_, err := e.Embed(context.Background(), "embed_test", []string{"x"})
	require.Error(t, err)
	assert.Equal(t, 1, fake.Calls, "4xx is not retried")

	fake.Err, fake.Calls = &StatusError{Provider: "fake", Code: 503, Msg: "busy"}, 0
	_, err = e.Embed(context.Background(), "embed_test", []string{"y"})
	require.Error(t, err)
	assert.Equal(t, 3, fake.Calls, "5xx retried twice")

	var nilEmb *Embedder
	_, err = nilEmb.Embed(context.Background(), "t", []string{"z"})
	require.ErrorIs(t, err, ErrNoProvider)
}
