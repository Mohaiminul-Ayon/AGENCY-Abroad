package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Groq calls Groq's OpenAI-compatible chat completions API.
type Groq struct {
	apiKey, model, baseURL string
	http                   *http.Client
}

// NewGroq builds a Groq provider. baseURL "" means the public API.
func NewGroq(apiKey, model, baseURL string) *Groq {
	if baseURL == "" {
		baseURL = "https://api.groq.com/openai/v1"
	}
	return &Groq{apiKey: apiKey, model: model, baseURL: baseURL, http: http.DefaultClient}
}

func (g *Groq) Name() string  { return "groq" }
func (g *Groq) Model() string { return g.model }

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (g *Groq) Generate(ctx context.Context, req Request) (Response, error) {
	body := map[string]any{"model": g.model, "messages": []chatMessage{
		{Role: "system", Content: req.System}, {Role: "user", Content: req.Prompt},
	}}
	if req.JSON {
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	b, err := json.Marshal(body)
	if err != nil {
		return Response{}, fmt.Errorf("groq: marshal request: %w", err)
	}
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return Response{}, fmt.Errorf("groq: build request: %w", err)
	}
	hreq.Header.Set("Authorization", "Bearer "+g.apiKey)
	hreq.Header.Set("Content-Type", "application/json")

	res, err := g.http.Do(hreq)
	if err != nil {
		return Response{}, fmt.Errorf("groq: send: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return Response{}, fmt.Errorf("groq: read body: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return Response{}, &StatusError{Provider: "groq", Code: res.StatusCode, Msg: truncate(string(raw), 300)}
	}

	var out struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Response{}, fmt.Errorf("groq: decode response: %w", err)
	}
	if len(out.Choices) == 0 {
		return Response{}, fmt.Errorf("groq: empty choices")
	}
	return Response{
		Text: out.Choices[0].Message.Content, Provider: "groq", Model: g.model,
		TokensIn: out.Usage.PromptTokens, TokensOut: out.Usage.CompletionTokens,
	}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
