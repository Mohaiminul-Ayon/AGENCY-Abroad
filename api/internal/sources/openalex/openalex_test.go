package openalex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// server serves testdata files by path and records the last request.
func server(t *testing.T, files map[string]string) (*Client, *http.Request) {
	t.Helper()
	last := &http.Request{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*last = *r
		f, ok := files[r.URL.Path]
		if !ok {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		b, err := os.ReadFile("testdata/" + f)
		require.NoError(t, err)
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	c := New("key-123")
	c.BaseURL = srv.URL
	return c, last
}

func TestSearchTopics(t *testing.T) {
	c, last := server(t, map[string]string{"/topics": "topics.json"})
	got, err := c.SearchTopics(context.Background(), "nlp", 2)
	require.NoError(t, err)
	assert.Equal(t, []Topic{{"T10181", "Natural Language Processing Techniques"}, {"T12072", "Machine Learning and Algorithms"}}, got)
	assert.Equal(t, "nlp", last.URL.Query().Get("search"))
	assert.Equal(t, "Bearer key-123", last.Header.Get("Authorization"), "API key sent as a header, not in the URL")
}

func TestAuthors(t *testing.T) {
	c, last := server(t, map[string]string{"/authors": "authors.json"})
	topics := []string{"T1", "T2", "T3", "T4", "T5", "T6", "T7", "T8", "T9", "T10", "T11"}
	got, err := c.Authors(context.Background(), AuthorQuery{TopicIDs: topics, Countries: []string{"DE", "CA"}, MinWorks: 15, PerPage: 500})
	require.NoError(t, err)
	q := last.URL.Query()
	assert.Equal(t, "topics.id:T1|T2|T3|T4|T5|T6|T7|T8|T9|T10,last_known_institutions.country_code:DE|CA,works_count:>15", q.Get("filter"), "capped at 10 topics")
	assert.Equal(t, "100", q.Get("per-page"), "per-page capped at 100")
	assert.Equal(t, "cited_by_count:desc", q.Get("sort"))

	require.Len(t, got, 2)
	a := got[0]
	assert.Equal(t, "A1001", a.ID)
	assert.Equal(t, "Ada Example", a.Name, "whitespace collapsed")
	assert.Equal(t, "0000-0002-1825-0097", a.ORCID)
	assert.Equal(t, 40, a.HIndex)
	assert.Equal(t, []Institution{{"I1", "Example University", "DE"}}, a.Institutions)
	assert.Equal(t, 2025, a.LastActive, "latest year with works, order-independent, zero years ignored")
	assert.Equal(t, "", got[1].ORCID)
	assert.Zero(t, got[1].LastActive)

	none, err := c.Authors(context.Background(), AuthorQuery{Countries: []string{"DE"}})
	require.NoError(t, err)
	assert.Empty(t, none, "no topics → no request")
}

func TestAuthorsByORCID(t *testing.T) {
	c, last := server(t, map[string]string{"/authors": "authors.json"})
	got, err := c.AuthorsByORCID(context.Background(), []string{"0000-0002-1825-0097", "0000-0001-0000-0001"})
	require.NoError(t, err)
	assert.Equal(t, "orcid:0000-0002-1825-0097|0000-0001-0000-0001", last.URL.Query().Get("filter"))
	assert.Equal(t, "works_count:desc", last.URL.Query().Get("sort"))
	require.Len(t, got, 2)
	assert.Equal(t, "0000-0002-1825-0097", got[0].ORCID)

	none, err := c.AuthorsByORCID(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestInstitutionHomepages(t *testing.T) {
	c, last := server(t, map[string]string{"/institutions": "institutions.json"})
	got, err := c.InstitutionHomepages(context.Background(), []string{"I31512782", "I1"})
	require.NoError(t, err)
	assert.Equal(t, "openalex:I31512782|I1", last.URL.Query().Get("filter"))
	assert.Equal(t, map[string]string{"I31512782": "https://www.tu-darmstadt.de"}, got, "no homepage → absent")

	none, err := c.InstitutionHomepages(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestRecentWorksAndAbstract(t *testing.T) {
	c, last := server(t, map[string]string{"/works": "works.json"})
	got, err := c.RecentWorks(context.Background(), []string{"A1001", "A1002"}, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 100)
	require.NoError(t, err)
	assert.Equal(t, "authorships.author.id:A1001|A1002,from_publication_date:2025-01-01", last.URL.Query().Get("filter"))
	require.Len(t, got, 2)
	assert.Equal(t, Work{ID: "W1", DOI: "10.1145/abc.1", Title: "Fast tokenizers", Year: 2026, Date: "2026-11-08",
		Abstract: "We study fast tokenizers.", Authors: []string{"A1001"}}, got[0], "null author ids dropped")
	assert.Equal(t, "Untitled preprint", got[1].Title, "falls back to display_name")
	assert.Equal(t, "", got[1].Abstract)
}

func TestLookupsAndErrors(t *testing.T) {
	c, last := server(t, map[string]string{"/works/doi:10.1145/ABC.1": "works.json"})
	_, err := c.WorkByDOI(context.Background(), "10.1145/ABC.1")
	require.NoError(t, err)
	assert.Equal(t, "/works/doi:10.1145/ABC.1", last.URL.Path)

	_, err = c.AuthorByORCID(context.Background(), "0000-0002-1825-0097")
	var se *StatusError
	require.ErrorAs(t, err, &se)
	assert.Equal(t, 404, se.Code)
}

func TestClean(t *testing.T) {
	assert.Equal(t, "a b", clean("a\x00\n\t b", 10))
	assert.Equal(t, "ab", clean("abcdef", 2))
}
