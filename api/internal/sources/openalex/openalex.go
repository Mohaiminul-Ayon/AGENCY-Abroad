// Package openalex is a small client for the OpenAlex REST API (https://help.openalex.org):
// topics, authors and works. Responses are external data: decoded into typed structs,
// trimmed, and never used as instructions.
package openalex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the public API.
const DefaultBaseURL = "https://api.openalex.org"

// Client calls OpenAlex. APIKey is optional: without it OpenAlex allows 10 req/s and a
// smaller daily budget, which is enough for a few refreshes a day.
type Client struct {
	HTTP    *http.Client
	BaseURL string
	APIKey  string
}

// New builds a client with a 15s timeout.
func New(apiKey string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 15 * time.Second}, BaseURL: DefaultBaseURL, APIKey: apiKey}
}

// Topic is an OpenAlex research topic.
type Topic struct {
	ID   string // short form, e.g. "T10320"
	Name string
}

// Institution is an author's last known institution.
type Institution struct {
	ID          string
	Name        string
	CountryCode string // ISO 3166-1 alpha-2, upper case
}

// Author is a researcher.
type Author struct {
	ID           string // short form, e.g. "A5023888391"
	Name         string
	ORCID        string // bare iD, e.g. "0000-0002-1825-0097", or ""
	WorksCount   int
	CitedBy      int
	HIndex       int
	Institutions []Institution
	Topics       []Topic
	LastActive   int // latest year with at least one work, 0 if unknown
}

// Work is a paper.
type Work struct {
	ID       string // short form, e.g. "W2741809807"
	DOI      string // bare DOI, e.g. "10.1145/3292500.3330701", or ""
	Title    string
	Year     int
	Date     string // publication_date, YYYY-MM-DD
	Abstract string
	Authors  []string // short author IDs
}

// URL is the public page for a short OpenAlex ID.
func URL(id string) string { return "https://openalex.org/" + id }

// SearchTopics returns up to n topics for a free-text query.
func (c *Client) SearchTopics(ctx context.Context, query string, n int) ([]Topic, error) {
	var res struct {
		Results []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"results"`
	}
	q := url.Values{"search": {query}, "per-page": {strconv.Itoa(clamp(n, 1, 25))}}
	if err := c.get(ctx, "/topics", q, &res); err != nil {
		return nil, fmt.Errorf("openalex search topics %q: %w", query, err)
	}
	out := make([]Topic, 0, len(res.Results))
	for _, r := range res.Results {
		out = append(out, Topic{ID: shortID(r.ID), Name: clean(r.DisplayName, 120)})
	}
	return out, nil
}

// AuthorQuery selects candidate supervisors.
type AuthorQuery struct {
	TopicIDs  []string // ≤ 10: more than 10 OR values drops OpenAlex to 1 req/s
	Countries []string // ISO codes
	MinWorks  int
	PerPage   int // ≤ 100
}

// Authors finds researchers on any of the topics at institutions in any of the countries,
// most cited first.
func (c *Client) Authors(ctx context.Context, aq AuthorQuery) ([]Author, error) {
	if len(aq.TopicIDs) == 0 || len(aq.Countries) == 0 {
		return nil, nil
	}
	if len(aq.TopicIDs) > 10 {
		aq.TopicIDs = aq.TopicIDs[:10]
	}
	filter := fmt.Sprintf("topics.id:%s,last_known_institutions.country_code:%s,works_count:>%d",
		strings.Join(aq.TopicIDs, "|"), strings.Join(aq.Countries, "|"), aq.MinWorks)
	q := url.Values{"filter": {filter}, "sort": {"cited_by_count:desc"}, "per-page": {strconv.Itoa(clamp(aq.PerPage, 1, 100))}}
	var res struct {
		Results []authorJSON `json:"results"`
	}
	if err := c.get(ctx, "/authors", q, &res); err != nil {
		return nil, fmt.Errorf("openalex authors: %w", err)
	}
	out := make([]Author, 0, len(res.Results))
	for _, a := range res.Results {
		out = append(out, a.toAuthor())
	}
	return out, nil
}

// AuthorByORCID looks up one author by bare ORCID iD.
func (c *Client) AuthorByORCID(ctx context.Context, orcid string) (Author, error) {
	var a authorJSON
	if err := c.get(ctx, "/authors/orcid:"+url.PathEscape(orcid), nil, &a); err != nil {
		return Author{}, fmt.Errorf("openalex author orcid %s: %w", orcid, err)
	}
	return a.toAuthor(), nil
}

// AuthorsByORCID looks up to 100 authors in one request (one OR filter); unknown iDs are absent.
func (c *Client) AuthorsByORCID(ctx context.Context, orcids []string) ([]Author, error) {
	if len(orcids) == 0 {
		return nil, nil
	}
	if len(orcids) > 100 {
		orcids = orcids[:100]
	}
	// Split profiles share an ORCID, so 100 iDs can return over 100 rows: most works first keeps the main ones.
	q := url.Values{"filter": {"orcid:" + strings.Join(orcids, "|")}, "sort": {"works_count:desc"}, "per-page": {"100"}}
	var res struct {
		Results []authorJSON `json:"results"`
	}
	if err := c.get(ctx, "/authors", q, &res); err != nil {
		return nil, fmt.Errorf("openalex authors by orcid: %w", err)
	}
	out := make([]Author, 0, len(res.Results))
	for _, a := range res.Results {
		out = append(out, a.toAuthor())
	}
	return out, nil
}

// InstitutionHomepages maps up to 100 short institution IDs to their homepage URLs, in one
// request; institutions without one are absent.
func (c *Client) InstitutionHomepages(ctx context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	if len(ids) == 0 {
		return out, nil
	}
	if len(ids) > 100 {
		ids = ids[:100]
	}
	q := url.Values{"filter": {"openalex:" + strings.Join(ids, "|")}, "select": {"id,homepage_url"}, "per-page": {"100"}}
	var res struct {
		Results []struct {
			ID          string `json:"id"`
			HomepageURL string `json:"homepage_url"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/institutions", q, &res); err != nil {
		return nil, fmt.Errorf("openalex institutions: %w", err)
	}
	for _, r := range res.Results {
		if r.HomepageURL != "" {
			out[shortID(r.ID)] = r.HomepageURL
		}
	}
	return out, nil
}

// WorkByDOI looks up one work by bare DOI.
func (c *Client) WorkByDOI(ctx context.Context, doi string) (Work, error) {
	var w workJSON
	// DOIs contain "/", which must stay literal in this path form.
	if err := c.get(ctx, "/works/doi:"+doi, nil, &w); err != nil {
		return Work{}, fmt.Errorf("openalex work doi %s: %w", doi, err)
	}
	return w.toWork(), nil
}

// RecentWorks returns works by any of the authors (≤ 100 IDs) published since the date,
// newest first, at most perPage (≤ 100).
func (c *Client) RecentWorks(ctx context.Context, authorIDs []string, since time.Time, perPage int) ([]Work, error) {
	if len(authorIDs) == 0 {
		return nil, nil
	}
	if len(authorIDs) > 100 {
		authorIDs = authorIDs[:100]
	}
	filter := fmt.Sprintf("authorships.author.id:%s,from_publication_date:%s", strings.Join(authorIDs, "|"), since.Format("2006-01-02"))
	q := url.Values{"filter": {filter}, "sort": {"publication_date:desc"}, "per-page": {strconv.Itoa(clamp(perPage, 1, 100))}}
	var res struct {
		Results []workJSON `json:"results"`
	}
	if err := c.get(ctx, "/works", q, &res); err != nil {
		return nil, fmt.Errorf("openalex recent works: %w", err)
	}
	out := make([]Work, 0, len(res.Results))
	for _, w := range res.Results {
		out = append(out, w.toWork())
	}
	return out, nil
}

// StatusError is a non-2xx response.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string { return fmt.Sprintf("status %d: %s", e.Code, e.Body) }

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	if q == nil {
		q = url.Values{}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.BaseURL, "/")+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	body := io.LimitReader(res.Body, 8<<20)
	if res.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(body, 300))
		return &StatusError{Code: res.StatusCode, Body: strings.TrimSpace(string(b))}
	}
	if err := json.NewDecoder(body).Decode(out); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

type authorJSON struct {
	ID           string `json:"id"`
	DisplayName  string `json:"display_name"`
	ORCID        string `json:"orcid"`
	WorksCount   int    `json:"works_count"`
	CitedByCount int    `json:"cited_by_count"`
	SummaryStats struct {
		HIndex int `json:"h_index"`
	} `json:"summary_stats"`
	LastKnownInstitutions []struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		CountryCode string `json:"country_code"`
	} `json:"last_known_institutions"`
	Topics []struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"topics"`
	CountsByYear []struct {
		Year       int `json:"year"`
		WorksCount int `json:"works_count"`
	} `json:"counts_by_year"`
}

func (a authorJSON) toAuthor() Author {
	out := Author{
		ID: shortID(a.ID), Name: clean(a.DisplayName, 120), ORCID: strings.TrimPrefix(a.ORCID, "https://orcid.org/"),
		WorksCount: a.WorksCount, CitedBy: a.CitedByCount, HIndex: a.SummaryStats.HIndex,
	}
	for _, i := range a.LastKnownInstitutions {
		out.Institutions = append(out.Institutions, Institution{ID: shortID(i.ID), Name: clean(i.DisplayName, 160), CountryCode: strings.ToUpper(i.CountryCode)})
	}
	for _, t := range a.Topics {
		out.Topics = append(out.Topics, Topic{ID: shortID(t.ID), Name: clean(t.DisplayName, 120)})
	}
	// counts_by_year order isn't guaranteed (OpenAlex docs).
	for _, c := range a.CountsByYear {
		if c.WorksCount > 0 && c.Year > out.LastActive {
			out.LastActive = c.Year
		}
	}
	return out
}

type workJSON struct {
	ID                    string           `json:"id"`
	DOI                   string           `json:"doi"`
	Title                 string           `json:"title"`
	DisplayName           string           `json:"display_name"`
	PublicationYear       int              `json:"publication_year"`
	PublicationDate       string           `json:"publication_date"`
	AbstractInvertedIndex map[string][]int `json:"abstract_inverted_index"`
	Authorships           []struct {
		Author struct {
			ID string `json:"id"`
		} `json:"author"`
	} `json:"authorships"`
}

func (w workJSON) toWork() Work {
	title := w.Title
	if title == "" {
		title = w.DisplayName
	}
	out := Work{
		ID: shortID(w.ID), DOI: strings.TrimPrefix(strings.ToLower(w.DOI), "https://doi.org/"),
		Title: clean(title, 300), Year: w.PublicationYear, Date: w.PublicationDate,
		Abstract: clean(Abstract(w.AbstractInvertedIndex), 2000),
	}
	for _, a := range w.Authorships {
		if a.Author.ID != "" {
			out.Authors = append(out.Authors, shortID(a.Author.ID))
		}
	}
	return out
}

// Abstract rebuilds text from OpenAlex's inverted index (word → positions).
func Abstract(idx map[string][]int) string {
	type pos struct {
		at   int
		word string
	}
	var words []pos
	for w, ps := range idx {
		for _, p := range ps {
			words = append(words, pos{p, w})
		}
	}
	sort.Slice(words, func(i, j int) bool { return words[i].at < words[j].at })
	parts := make([]string, len(words))
	for i, w := range words {
		parts[i] = w.word
	}
	return strings.Join(parts, " ")
}

// shortID turns "https://openalex.org/A123" into "A123".
func shortID(id string) string { return id[strings.LastIndex(id, "/")+1:] }

// clean collapses whitespace, drops control characters and caps length (external text).
func clean(s string, max int) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\n' || r == '\t' || r == '\r' || r < 0x20 }), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}

func clamp(n, lo, hi int) int { return max(lo, min(n, hi)) }
