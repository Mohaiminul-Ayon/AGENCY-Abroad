package llm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"
	"unicode"

	"google.golang.org/genai"
)

// EmbedDims is the vector size stored in Postgres (profile_embeddings, professors).
// Changing it needs a migration and a full re-embed.
const EmbedDims = 768

// EmbedProvider turns texts into vectors of EmbedDims floats, in input order.
type EmbedProvider interface {
	Name() string
	Model() string
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// Embedder adds batching, retries, a per-text cache and llm_calls logging to an EmbedProvider.
type Embedder struct {
	p       EmbedProvider
	obs     Observer
	retries int
	backoff time.Duration
	batch   int

	mu    sync.Mutex
	cache map[string][]float32 // shortcut: per-process cache; professors also skip re-embedding via content_hash in the DB
}

// NewEmbedder builds an Embedder. obs may be nil.
func NewEmbedder(obs Observer, p EmbedProvider) *Embedder {
	return &Embedder{p: p, obs: obs, retries: 2, backoff: 500 * time.Millisecond, batch: 100, cache: map[string][]float32{}}
}

// Embed returns one vector per text. task labels the llm_calls rows (e.g. "embed_professor").
func (e *Embedder) Embed(ctx context.Context, task string, texts []string) ([][]float32, error) {
	if e == nil || e.p == nil {
		return nil, ErrNoProvider
	}
	out := make([][]float32, len(texts))
	var missIdx []int
	e.mu.Lock()
	for i, t := range texts {
		if v, ok := e.cache[e.key(t)]; ok {
			out[i] = v
		} else {
			missIdx = append(missIdx, i)
		}
	}
	e.mu.Unlock()
	if hits := len(texts) - len(missIdx); hits > 0 {
		e.record(ctx, Call{Provider: e.p.Name(), Model: e.p.Model(), Task: task, CacheHit: true})
	}

	for start := 0; start < len(missIdx); start += e.batch {
		idx := missIdx[start:min(start+e.batch, len(missIdx))]
		chunk := make([]string, len(idx))
		for j, i := range idx {
			chunk[j] = texts[i]
		}
		vecs, err := e.embedWithRetry(ctx, task, chunk)
		if err != nil {
			return nil, err
		}
		if len(vecs) != len(chunk) {
			return nil, fmt.Errorf("embed %s: got %d vectors for %d texts", task, len(vecs), len(chunk))
		}
		e.mu.Lock()
		for j, i := range idx {
			if len(vecs[j]) != EmbedDims {
				e.mu.Unlock()
				return nil, fmt.Errorf("embed %s: vector has %d dims, want %d", task, len(vecs[j]), EmbedDims)
			}
			out[i] = vecs[j]
			e.cache[e.key(texts[i])] = vecs[j]
		}
		e.mu.Unlock()
	}
	return out, nil
}

func (e *Embedder) embedWithRetry(ctx context.Context, task string, texts []string) ([][]float32, error) {
	var err error
	for attempt := 0; attempt <= e.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(e.backoff << (attempt - 1)):
			}
		}
		start := time.Now()
		var vecs [][]float32
		vecs, err = e.p.Embed(ctx, texts)
		e.record(ctx, Call{Provider: e.p.Name(), Model: e.p.Model(), Task: task, TokensIn: len(texts), Latency: time.Since(start), Err: err})
		if err == nil {
			return vecs, nil
		}
		if !retryable(err) {
			break
		}
	}
	return nil, fmt.Errorf("embed %s: %w", task, err)
}

func (e *Embedder) key(text string) string {
	sum := sha256.Sum256([]byte(e.p.Model() + "\x00" + text))
	return hex.EncodeToString(sum[:])
}

func (e *Embedder) record(ctx context.Context, c Call) {
	if e.obs != nil {
		e.obs.LLMCall(ctx, c)
	}
}

// GeminiEmbedder calls Gemini's embedding model. Same free-tier caveat as Gemini (rule 6):
// only profile/research text goes here, never documents.
type GeminiEmbedder struct {
	client *genai.Client
	model  string
}

// NewGeminiEmbedder builds the embedding provider, e.g. model "gemini-embedding-001".
func NewGeminiEmbedder(ctx context.Context, apiKey, model string) (*GeminiEmbedder, error) {
	c, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil, fmt.Errorf("gemini embed: new client: %w", err)
	}
	return &GeminiEmbedder{client: c, model: model}, nil
}

func (g *GeminiEmbedder) Name() string  { return "gemini" }
func (g *GeminiEmbedder) Model() string { return g.model }

func (g *GeminiEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	contents := make([]*genai.Content, len(texts))
	for i, t := range texts {
		contents[i] = genai.NewContentFromText(t, genai.RoleUser)
	}
	dims := int32(EmbedDims)
	res, err := g.client.Models.EmbedContent(ctx, g.model, contents, &genai.EmbedContentConfig{
		TaskType: "SEMANTIC_SIMILARITY", OutputDimensionality: &dims,
	})
	if err != nil {
		var apiErr genai.APIError
		if errors.As(err, &apiErr) {
			return nil, &StatusError{Provider: "gemini", Code: apiErr.Code, Msg: truncate(apiErr.Message, 300)}
		}
		return nil, fmt.Errorf("gemini: embed: %w", err)
	}
	out := make([][]float32, len(res.Embeddings))
	for i, e := range res.Embeddings {
		out[i] = e.Values
	}
	return out, nil
}

// FakeEmbedder returns deterministic bag-of-words vectors for tests: texts sharing words
// get higher cosine similarity, equal texts get equal vectors.
type FakeEmbedder struct {
	Err   error
	mu    sync.Mutex
	Calls int
}

func (f *FakeEmbedder) Name() string  { return "fake" }
func (f *FakeEmbedder) Model() string { return "fake-embed" }

func (f *FakeEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return nil, f.Err
	}
	out := make([][]float32, len(texts))
	for i, t := range texts {
		v := make([]float32, EmbedDims)
		for _, w := range strings.FieldsFunc(strings.ToLower(t), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			h := fnv.New32a()
			_, _ = h.Write([]byte(w))
			v[h.Sum32()%EmbedDims]++
		}
		out[i] = v
	}
	return out, nil
}
