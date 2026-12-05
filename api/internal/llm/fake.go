package llm

import (
	"context"
	"sync"
)

// Fake is a scripted Provider for tests: it returns Errs in order, then Text.
// Unit tests never call real models.
type Fake struct {
	ProviderName string
	Text         string
	Errs         []error

	mu    sync.Mutex
	Calls int
}

func (f *Fake) Name() string  { return f.ProviderName }
func (f *Fake) Model() string { return "fake-model" }

func (f *Fake) Generate(_ context.Context, _ Request) (Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if len(f.Errs) > 0 {
		err := f.Errs[0]
		f.Errs = f.Errs[1:]
		return Response{}, err
	}
	return Response{Text: f.Text, Provider: f.ProviderName, Model: "fake-model", TokensIn: 10, TokensOut: 5}, nil
}
