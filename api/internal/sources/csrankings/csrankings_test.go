package csrankings

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Shapes copied from the real files (made-up people).
const (
	facultyCSV = `name,affiliation,homepage,scholarid,orcid
Ada Nlp,TU Example,http://www.tu-example.de/ada,abcAAAAJ,0000-0002-1825-0097
Bo Old,TU Example,https://bo.example.org,NOSCHOLARPAGE,0000-0001-0000-0001
Cy Nowhere,Unknown Univ,https://cy.example.org,,0000-0001-0000-0002
Di Plain,Big State,cs.bigstate.edu/di,xyzAAAAJ,not-an-orcid
Ada Nlp,Other Univ,https://dup.example.org,,
`
	institutionsCSV = `institution,region,countryabbrv,homepage
TU Example,europe,de,https://tu-example.de
Big State,northamerica,us,https://bigstate.edu
`
	authorInfoCSV = `"name","dept","area","count","adjustedcount","year"
Ada Nlp,TU Example,acl,1.0,0.5,2025
Ada Nlp,TU Example,emnlp,1.0,0.25,2024
Ada Nlp,TU Example,icml,1.0,0.333333,2023
Ada Nlp,TU Example,acl,1.0,1.0,2010
Ada Nlp,TU Example,notavenue,1.0,1.0,2025
Bo Old,TU Example,sosp,1.0,1.0,2012
Cy Nowhere,Unknown Univ,cvpr,1.0,1.0,2025
Di Plain,Big State,sigcse,1.0,2.0,2026
`
)

func TestParse(t *testing.T) {
	got, st, err := Parse(strings.NewReader(facultyCSV), strings.NewReader(institutionsCSV), strings.NewReader(authorInfoCSV), 2022)
	require.NoError(t, err)
	assert.Equal(t, Stats{Faculty: 4, Kept: 2, NoCountry: 1, NoRecentPub: 1}, st, "duplicate name counted once")
	require.Len(t, got, 2)

	ada := got[0]
	assert.Equal(t, "Ada Nlp", ada.Name)
	assert.Equal(t, "DE", ada.Country)
	assert.Equal(t, map[string]float64{"nlp": 0.75, "mlmining": 0.33}, ada.AreaCounts, "old and unknown venues ignored, rounded")
	assert.Equal(t, 2025, ada.LastYear)
	assert.Equal(t, "http://www.tu-example.de/ada", *ada.Homepage)
	assert.Equal(t, "0000-0002-1825-0097", *ada.ORCID)
	assert.Equal(t, "abcAAAAJ", *ada.ScholarID)

	di := got[1]
	assert.Equal(t, "US", di.Country)
	assert.Equal(t, "https://cs.bigstate.edu/di", *di.Homepage, "scheme added")
	assert.Nil(t, di.ORCID, "invalid ORCID dropped")
}

func TestParseMissingColumn(t *testing.T) {
	_, _, err := Parse(strings.NewReader("name,affiliation\nA,B\n"), strings.NewReader(institutionsCSV), strings.NewReader(authorInfoCSV), 2022)
	require.ErrorContains(t, err, `missing column "homepage"`)
}

func TestAreas(t *testing.T) {
	assert.Len(t, Areas, 27)
	venues := map[string]bool{}
	for _, a := range Areas {
		for _, v := range a.Venues {
			assert.False(t, venues[v], "venue %s in two areas", v)
			venues[v] = true
		}
	}
	assert.True(t, IsArea("nlp"))
	assert.False(t, IsArea("cooking"))
	assert.Equal(t, []string{"Natural language processing", "Robotics"}, AreaNames([]string{"nlp", "bad", "robotics"}))
}

func TestHomepage(t *testing.T) {
	assert.Nil(t, homepage(""))
	assert.Nil(t, homepage("javascript:alert(1)"))
	assert.Nil(t, homepage("ftp://x.example.org"))
	assert.Nil(t, homepage("localhost"))
}

func TestValidORCID(t *testing.T) {
	assert.True(t, validORCID("0000-0002-1825-0097"))  // ORCID's own example
	assert.True(t, validORCID("0000-0002-5266-8091"))  // real faculty iD
	assert.True(t, validORCID("0000-0002-1694-233X"))  // X check digit
	assert.False(t, validORCID("0000-0000-0000-0000")) // CSRankings placeholder
	assert.False(t, validORCID("0000-0002-1825-0098")) // typo
	assert.False(t, validORCID("0000-0002-1825"))
}

func TestDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/csrankings.csv" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, facultyCSV)
	}))
	defer srv.Close()
	ctx := context.Background()

	body, err := Download(ctx, srv.Client(), srv.URL+"/", "csrankings.csv")
	require.NoError(t, err)
	b, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, body.Close())
	assert.Equal(t, facultyCSV, string(b))

	_, err = Download(ctx, srv.Client(), srv.URL+"/", "missing.csv")
	require.ErrorContains(t, err, "status 404")
}
