package llm

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/genai"
)

// Gemini calls the Gemini API through the official Go SDK.
// Free-tier inputs may be used by Google to improve its products: never send
// documents or other sensitive personal data through this provider (rule 6).
type Gemini struct {
	client *genai.Client
	model  string
}

// NewGemini builds a Gemini provider.
func NewGemini(ctx context.Context, apiKey, model string) (*Gemini, error) {
	c, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil, fmt.Errorf("gemini: new client: %w", err)
	}
	return &Gemini{client: c, model: model}, nil
}

func (g *Gemini) Name() string  { return "gemini" }
func (g *Gemini) Model() string { return g.model }

func (g *Gemini) Generate(ctx context.Context, req Request) (Response, error) {
	cfg := &genai.GenerateContentConfig{}
	if req.System != "" {
		cfg.SystemInstruction = genai.NewContentFromText(req.System, genai.RoleUser)
	}
	if req.JSON {
		cfg.ResponseMIMEType = "application/json"
	}
	res, err := g.client.Models.GenerateContent(ctx, g.model, genai.Text(req.Prompt), cfg)
	if err != nil {
		var apiErr genai.APIError
		if errors.As(err, &apiErr) {
			return Response{}, &StatusError{Provider: "gemini", Code: apiErr.Code, Msg: truncate(apiErr.Message, 300)}
		}
		return Response{}, fmt.Errorf("gemini: generate: %w", err)
	}
	out := Response{Text: res.Text(), Provider: "gemini", Model: g.model}
	if u := res.UsageMetadata; u != nil {
		out.TokensIn, out.TokensOut = int(u.PromptTokenCount), int(u.CandidatesTokenCount)
	}
	return out, nil
}
