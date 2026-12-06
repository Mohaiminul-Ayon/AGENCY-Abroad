package orcid

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResearcherURLs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/0000-0002-1825-0097/researcher-urls", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Accept"))
		_, _ = w.Write([]byte(`{"researcher-url":[
			{"url-name":"Lab page","url":{"value":" https://lab.example.edu/ada "},"visibility":"public"},
			{"url-name":"Hidden","url":{"value":"https://x.example.org"},"visibility":"limited"},
			{"url-name":"Empty","url":null,"visibility":"public"}]}`))
	}))
	defer srv.Close()
	c := New()
	c.BaseURL = srv.URL
	got, err := c.ResearcherURLs(context.Background(), "0000-0002-1825-0097")
	require.NoError(t, err)
	assert.Equal(t, []Link{{Name: "Lab page", URL: "https://lab.example.edu/ada"}}, got)

	c.BaseURL = srv.URL + "/missing/"
	srv.Config.Handler = http.NotFoundHandler()
	_, err = c.ResearcherURLs(context.Background(), "0000-0002-1825-0097")
	assert.Error(t, err)
}
