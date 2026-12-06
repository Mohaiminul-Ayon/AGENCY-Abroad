// Package csrankings reads the CSRankings faculty data (github.com/emeryberger/CSrankings).
// The data is licensed CC BY-NC-ND 4.0: Agent Abroad uses it while the app is free (PRD F17.2)
// and credits CSRankings wherever a professor from it is shown.
package csrankings

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Area is one CSRankings research area (PRD F17.1).
type Area struct {
	Code, Group, Name string
	Venues            []string // CSRankings conference keys counted for this area
}

// Areas lists every area in PRD F17.1 order.
var Areas = []Area{
	{"ai", "ai", "Artificial intelligence", []string{"aaai", "ijcai"}},
	{"vision", "ai", "Computer vision", []string{"cvpr", "eccv", "iccv"}},
	{"mlmining", "ai", "Machine learning", []string{"icml", "kdd", "nips", "iclr"}},
	{"nlp", "ai", "Natural language processing", []string{"acl", "emnlp", "naacl"}},
	{"inforet", "ai", "Information retrieval and the web", []string{"sigir", "www"}},
	{"arch", "systems", "Computer architecture", []string{"asplos", "isca", "micro", "hpca"}},
	{"comm", "systems", "Computer networks", []string{"sigcomm", "nsdi"}},
	{"sec", "systems", "Computer security", []string{"ccs", "oakland", "usenixsec", "ndss", "pets"}},
	{"mod", "systems", "Databases", []string{"sigmod", "vldb", "icde", "pods"}},
	{"da", "systems", "Design automation", []string{"dac", "iccad"}},
	{"bed", "systems", "Embedded and real-time systems", []string{"emsoft", "rtas", "rtss"}},
	{"hpc", "systems", "High-performance computing", []string{"hpdc", "ics", "sc"}},
	{"mobile", "systems", "Mobile computing", []string{"mobicom", "mobisys", "sensys"}},
	{"metrics", "systems", "Measurement and performance analysis", []string{"imc", "sigmetrics"}},
	{"ops", "systems", "Operating systems", []string{"osdi", "sosp", "eurosys", "fast", "usenixatc"}},
	{"plan", "systems", "Programming languages", []string{"popl", "pldi", "icfp", "oopsla"}},
	{"soft", "systems", "Software engineering", []string{"fse", "icse", "ase", "issta"}},
	{"act", "theory", "Algorithms and complexity", []string{"focs", "soda", "stoc"}},
	{"crypt", "theory", "Cryptography", []string{"crypto", "eurocrypt"}},
	{"log", "theory", "Logic and verification", []string{"cav", "lics"}},
	{"bio", "interdisciplinary", "Computational biology and bioinformatics", []string{"ismb", "recomb"}},
	{"graph", "interdisciplinary", "Computer graphics", []string{"siggraph", "siggraph-asia", "eurographics"}},
	{"ecom", "interdisciplinary", "Economics and computation", []string{"ec", "wine"}},
	{"chi", "interdisciplinary", "Human-computer interaction", []string{"chiconf", "ubicomp", "uist"}},
	{"robotics", "interdisciplinary", "Robotics", []string{"icra", "iros", "rss"}},
	{"visualization", "interdisciplinary", "Visualization", []string{"vis", "vr"}},
	{"csed", "interdisciplinary", "Computer science education", []string{"sigcse"}},
}

var (
	areaByCode  = map[string]Area{}
	areaByVenue = map[string]string{}
)

func init() {
	for _, a := range Areas {
		areaByCode[a.Code] = a
		for _, v := range a.Venues {
			areaByVenue[v] = a.Code
		}
	}
}

// IsArea reports whether code is a known area code.
func IsArea(code string) bool { _, ok := areaByCode[code]; return ok }

// AreaNames returns the English names of the known codes, in input order.
func AreaNames(codes []string) []string {
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if a, ok := areaByCode[c]; ok {
			out = append(out, a.Name)
		}
	}
	return out
}

// Faculty is one professor with recent area activity.
type Faculty struct {
	Name        string             `json:"name"`
	Affiliation string             `json:"affiliation"`
	Country     string             `json:"country"`
	Homepage    *string            `json:"homepage"`
	ScholarID   *string            `json:"scholar_id"`
	ORCID       *string            `json:"orcid"`
	AreaCounts  map[string]float64 `json:"area_counts"`
	LastYear    int                `json:"last_year"`
}

// Stats counts what Parse kept and dropped.
type Stats struct {
	Faculty     int `json:"faculty"`
	Kept        int `json:"kept"`
	NoCountry   int `json:"no_country"`
	NoRecentPub int `json:"no_recent_pub"`
}

var (
	orcidRe   = regexp.MustCompile(`^\d{4}-\d{4}-\d{4}-\d{3}[\dX]$`)
	countryRe = regexp.MustCompile(`^[A-Z]{2}$`)
)

// Parse joins csrankings.csv (faculty), institutions.csv (country) and generated-author-info.csv
// (papers per venue and year). Area counts cover papers from sinceYear on; faculty without any
// are dropped, since no area filter can match them.
func Parse(faculty, institutions, authorInfo io.Reader, sinceYear int) ([]Faculty, Stats, error) {
	var st Stats
	countries := map[string]string{}
	if err := eachRow(institutions, []string{"institution", "countryabbrv"}, func(r []string) {
		if c := strings.ToUpper(strings.TrimSpace(r[1])); countryRe.MatchString(c) {
			countries[strings.TrimSpace(r[0])] = c
		}
	}); err != nil {
		return nil, st, fmt.Errorf("institutions.csv: %w", err)
	}

	type activity struct {
		counts map[string]float64
		last   int
	}
	acts := map[string]*activity{}
	if err := eachRow(authorInfo, []string{"name", "area", "adjustedcount", "year"}, func(r []string) {
		area, ok := areaByVenue[r[1]]
		year, yerr := strconv.Atoi(r[3])
		n, nerr := strconv.ParseFloat(r[2], 64)
		if !ok || yerr != nil || nerr != nil || n <= 0 {
			return
		}
		a := acts[r[0]]
		if a == nil {
			a = &activity{counts: map[string]float64{}}
			acts[r[0]] = a
		}
		a.last = max(a.last, year)
		if year >= sinceYear {
			a.counts[area] += n
		}
	}); err != nil {
		return nil, st, fmt.Errorf("generated-author-info.csv: %w", err)
	}

	var out []Faculty
	seen := map[string]bool{}
	if err := eachRow(faculty, []string{"name", "affiliation", "homepage", "scholarid", "orcid"}, func(r []string) {
		name, aff := strings.TrimSpace(r[0]), strings.TrimSpace(r[1])
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		st.Faculty++
		country, ok := countries[aff]
		if !ok {
			st.NoCountry++
			return
		}
		a := acts[name]
		if a == nil || len(a.counts) == 0 {
			st.NoRecentPub++
			return
		}
		for k, v := range a.counts {
			a.counts[k] = math.Round(v*100) / 100
		}
		f := Faculty{Name: name, Affiliation: aff, Country: country, Homepage: homepage(r[2]), AreaCounts: a.counts, LastYear: a.last}
		if id := strings.TrimSpace(r[3]); id != "" && id != "NOSCHOLARPAGE" {
			f.ScholarID = &id
		}
		if o := strings.TrimSpace(r[4]); validORCID(o) {
			f.ORCID = &o
		}
		out = append(out, f)
	}); err != nil {
		return nil, st, fmt.Errorf("csrankings.csv: %w", err)
	}
	st.Kept = len(out)
	return out, st, nil
}

// validORCID checks the format and the ISO 7064 mod 11-2 check digit. CSRankings fills
// 0000-0000-0000-0000 for people without one, which fails the check (OpenAlex maps it to a stranger).
func validORCID(s string) bool {
	if !orcidRe.MatchString(s) {
		return false
	}
	total := 0
	for _, c := range strings.ReplaceAll(s[:18], "-", "") {
		total = (total + int(c-'0')) * 2
	}
	check := (12 - total%11) % 11
	want := byte('0' + check)
	if check == 10 {
		want = 'X'
	}
	return s[18] == want
}

// homepage keeps http(s) links; CSRankings has a few without a scheme ("cs.example.edu/jane").
func homepage(raw string) *string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.Contains(u.Host, ".") {
		return nil
	}
	s = u.String()
	return &s
}

// eachRow calls fn with the named columns of every data row, in the order given.
func eachRow(r io.Reader, cols []string, fn func([]string)) error {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.ReuseRecord = true
	header, err := cr.Read()
	if err != nil {
		return fmt.Errorf("read header: %w", err)
	}
	idx := make([]int, len(cols))
	for i, c := range cols {
		idx[i] = -1
		for j, h := range header {
			if strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF")) == c {
				idx[i] = j
			}
		}
		if idx[i] < 0 {
			return fmt.Errorf("missing column %q", c)
		}
	}
	vals := make([]string, len(cols))
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read row: %w", err)
		}
		short := false
		for i, j := range idx {
			if j >= len(rec) {
				short = true
				break
			}
			vals[i] = rec[j]
		}
		if !short {
			fn(vals)
		}
	}
}

// BaseURL serves the raw CSV files from the CSRankings repository.
const BaseURL = "https://raw.githubusercontent.com/emeryberger/CSrankings/gh-pages/"

// maxFile caps one download; generated-author-info.csv is ~18 MB.
const maxFile = 128 << 20

// Download fetches one file from base (BaseURL in production). The caller closes the body.
func Download(ctx context.Context, hc *http.Client, base, name string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+name, nil)
	if err != nil {
		return nil, fmt.Errorf("csrankings %s: %w", name, err)
	}
	req.Header.Set("User-Agent", "AgentAbroad/1.0 (weekly faculty sync)")
	res, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("csrankings %s: %w", name, err)
	}
	if res.StatusCode != http.StatusOK {
		_ = res.Body.Close()
		return nil, fmt.Errorf("csrankings %s: status %d", name, res.StatusCode)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(res.Body, maxFile), res.Body}, nil
}

// HTTPClient is a client with a sane timeout for the downloads.
func HTTPClient() *http.Client { return &http.Client{Timeout: 5 * time.Minute} }
