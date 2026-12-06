// Package orcid reads researcher links from the ORCID public API (no key needed). Links are
// entered by the researchers themselves; they are external data, validated by the caller.
package orcid

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// BaseURL is the public API.
const BaseURL = "https://pub.orcid.org/v3.0"

// Client calls the ORCID public API.
type Client struct {
	HTTP    *http.Client
	BaseURL string
}

// New builds a client with a 10s timeout.
func New() *Client {
	return &Client{HTTP: &http.Client{Timeout: 10 * time.Second}, BaseURL: BaseURL}
}

// Link is one researcher URL as entered on ORCID.
type Link struct {
	Name string
	URL  string
}

// ProfileURL is the public ORCID page, the source of the links.
func ProfileURL(id string) string { return "https://orcid.org/" + id }

// ResearcherURLs returns the public researcher URLs of a bare ORCID iD.
func (c *Client) ResearcherURLs(ctx context.Context, id string) ([]Link, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.BaseURL, "/")+"/"+id+"/researcher-urls", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("orcid researcher urls %s: %w", id, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("orcid researcher urls %s: status %d", id, res.StatusCode)
	}
	var body struct {
		URLs []struct {
			Name string `json:"url-name"`
			URL  struct {
				Value string `json:"value"`
			} `json:"url"`
			Visibility string `json:"visibility"`
		} `json:"researcher-url"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode orcid researcher urls %s: %w", id, err)
	}
	var out []Link
	for _, u := range body.URLs {
		if u.Visibility == "public" && u.URL.Value != "" {
			out = append(out, Link{Name: strings.TrimSpace(u.Name), URL: strings.TrimSpace(u.URL.Value)})
		}
	}
	return out, nil
}
