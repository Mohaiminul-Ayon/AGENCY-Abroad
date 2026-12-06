// Package homepage fetches a professor's homepage (respecting robots.txt) and pulls out
// contact details with rules, no LLM. Pages are external data: only emails are extracted
// from them, and nothing in them is followed as an instruction.
package homepage

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/publicsuffix"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// UserAgent names the bot honestly; robots.txt rules for it or for "*" apply.
const UserAgent = "AgentAbroadBot/1.0 (study-abroad assistant; respects robots.txt)"

// ErrDisallowed means robots.txt forbids the fetch: keep the link, skip the page (PRD F17.6).
var ErrDisallowed = errors.New("disallowed by robots.txt")

// Page is a fetched HTML page.
type Page struct {
	URL  string // after redirects
	HTML string
}

// Fetcher downloads pages.
type Fetcher struct {
	HTTP *http.Client
}

// New builds a fetcher with a 6s timeout per request (slow sites just give no email).
func New() *Fetcher {
	return &Fetcher{HTTP: &http.Client{Timeout: 6 * time.Second}}
}

// Fetch returns the HTML at raw if robots.txt allows it. Only http(s) HTML, at most 2 MB.
func (f *Fetcher) Fetch(ctx context.Context, raw string) (Page, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Page{}, fmt.Errorf("fetch homepage %q: not an http(s) url", raw)
	}
	if ok, err := f.robotsAllow(ctx, u); err != nil {
		return Page{}, err
	} else if !ok {
		return Page{}, ErrDisallowed
	}
	res, err := f.get(ctx, u.String())
	if err != nil {
		return Page{}, fmt.Errorf("fetch homepage %s: %w", u, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("fetch homepage %s: status %d", u, res.StatusCode)
	}
	if mt, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type")); mt != "text/html" && mt != "application/xhtml+xml" {
		return Page{}, fmt.Errorf("fetch homepage %s: not html (%s)", u, mt)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return Page{}, fmt.Errorf("read homepage %s: %w", u, err)
	}
	return Page{URL: res.Request.URL.String(), HTML: string(b)}, nil
}

func (f *Fetcher) get(ctx context.Context, u string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	return f.HTTP.Do(req)
}

// robotsAllow follows RFC 9309: a missing robots.txt (4xx) allows all, an unreachable one
// (network error or 5xx) disallows all.
func (f *Fetcher) robotsAllow(ctx context.Context, u *url.URL) (bool, error) {
	res, err := f.get(ctx, u.Scheme+"://"+u.Host+"/robots.txt")
	if err != nil {
		return false, nil //nolint:nilerr // unreachable robots.txt means "don't fetch", not a failure
	}
	defer func() { _ = res.Body.Close() }()
	switch {
	case res.StatusCode >= 500:
		return false, nil
	case res.StatusCode >= 400:
		return true, nil
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 512<<10))
	if err != nil {
		return false, nil //nolint:nilerr // same as unreachable
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	return robotsAllows(string(b), path), nil
}

// robotsAllows applies the groups for our bot ("agentabroadbot") or, if none, for "*":
// the longest matching Allow/Disallow rule wins, Allow on ties; "*" and "$" are supported.
func robotsAllows(body, path string) bool {
	type rule struct {
		allow   bool
		pattern string
	}
	var mine, star []rule
	var agents []string
	inRules := false
	for _, line := range strings.Split(body, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if inRules {
				agents, inRules = nil, false
			}
			agents = append(agents, strings.ToLower(v))
		case "allow", "disallow":
			inRules = true
			if v == "" {
				continue // "Disallow:" with no path allows everything
			}
			r := rule{allow: k == "allow", pattern: v}
			if slices.Contains(agents, "agentabroadbot") {
				mine = append(mine, r)
			}
			if slices.Contains(agents, "*") {
				star = append(star, r)
			}
		}
	}
	rules := star
	if mine != nil {
		rules = mine
	}
	best, allowed := -1, true
	for _, r := range rules {
		if robotsMatch(r.pattern, path) && (len(r.pattern) > best || (len(r.pattern) == best && r.allow)) {
			best, allowed = len(r.pattern), r.allow
		}
	}
	return allowed
}

func robotsMatch(pattern, path string) bool {
	re := "^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")
	if strings.HasSuffix(re, `\$`) {
		re = strings.TrimSuffix(re, `\$`) + "$"
	}
	m, err := regexp.MatchString(re, path)
	return err == nil && m
}

var (
	// Obfuscated forms: "ada [at] uni-x [dot] de", "ada(at)uni-x.de", "ada {at} uni-x.de".
	atRe   = regexp.MustCompile(`(?i)\s*[\[({<]\s*at\s*[\])}>]\s*`)
	dotRe  = regexp.MustCompile(`(?i)\s*[\[({<]\s*dot\s*[\])}>]\s*`)
	tagRe  = regexp.MustCompile(`(?s)<!--.*?-->|<script.*?</script>|<style.*?</style>|<[^>]+>`)
	mailRe = regexp.MustCompile(`(?i)mailto:([^"'?>\s]+)`)
	addrRe = regexp.MustCompile(`(?i)\b[a-z0-9][a-z0-9._%+-]{0,63}@(?:[a-z0-9-]+\.)+[a-z]{2,24}\b`)
)

// Text is a page's visible text: scripts, styles and tags removed, entities decoded,
// whitespace collapsed. Good enough for extraction and quote checks, not for layout.
func Text(page string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(page, " "))), " ")
}

// Emails returns the distinct addresses on a page (lower case): mailto links, plain text,
// and common obfuscations.
func Emails(page string) []string {
	var out []string
	add := func(s string) {
		s = strings.ToLower(strings.Trim(s, ".,;:"))
		if addrRe.MatchString(s) && addrRe.FindString(s) == s && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, m := range mailRe.FindAllStringSubmatch(page, -1) {
		if s, err := url.PathUnescape(html.UnescapeString(m[1])); err == nil {
			add(s)
		}
	}
	text := html.UnescapeString(tagRe.ReplaceAllString(page, " "))
	text = dotRe.ReplaceAllString(atRe.ReplaceAllString(text, "@"), ".")
	for _, s := range addrRe.FindAllString(text, -1) {
		add(s)
	}
	return out
}

// Generic mailboxes are never a professor's own address (PRD F17.6).
var generic = []string{"info", "admin", "office", "contact", "webmaster", "secretary", "secretariat",
	"sekretariat", "support", "help", "noreply", "no-reply", "postmaster", "dean", "jobs", "hr",
	"press", "media", "abuse", "privacy", "datenschutz", "studium", "service"}

// PickEmail chooses the professor's address among page emails: on the page's own registrable
// domain (the caller checks the page is the university's), not a generic mailbox, and
// containing part of the name, so a department page listing many people never gives a wrong one.
func PickEmail(emails []string, name, pageHost string) string {
	site := Site(pageHost)
	if site == "" {
		return ""
	}
	tokens := nameTokens(name)
	for _, e := range emails {
		local, domain, _ := strings.Cut(e, "@")
		if Site(domain) != site || slices.Contains(generic, strings.Split(local, ".")[0]) {
			continue
		}
		flat := strings.NewReplacer(".", "", "-", "", "_", "").Replace(local)
		for _, t := range tokens {
			if strings.Contains(flat, t) {
				return e
			}
		}
	}
	return ""
}

// nameTokens are the ASCII-folded name parts of 3+ letters ("Goran Glavaš" → goran, glavas).
// German umlauts also give their "ue" spelling (Hüllermeier → hullermeier, huellermeier).
func nameTokens(name string) []string {
	lower := strings.ToLower(name)
	umlaut := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(lower)
	var out []string
	for _, s := range []string{fold(lower), fold(umlaut)} {
		for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r < 'a' || r > 'z' }) {
			if len(f) >= 3 && !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
	}
	return out
}

func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		return s
	}
	return strings.NewReplacer("ß", "ss", "ø", "o", "ł", "l", "æ", "ae", "đ", "d").Replace(out)
}

// Site is the registrable domain ("cs.tu-darmstadt.de" → "tu-darmstadt.de"), "" if unknown.
func Site(host string) string {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	s, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return ""
	}
	return s
}

// CleanURL keeps http(s) links with a dotted host, adding https:// when the scheme is missing.
func CleanURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.Contains(u.Hostname(), ".") {
		return ""
	}
	return u.String()
}

// Profile sites are not a way to contact someone (and Scholar must not be scraped).
var notContact = []string{"scholar.google.", "orcid.org", "dblp.", "semanticscholar.org", "researchgate.net",
	"scopus.com", "webofscience.com", "publons.com", "academia.edu", "twitter.com", "x.com", "github.com",
	"youtube.com", "facebook.com", "mendeley.com", "loop.frontiersin.org", "wikipedia.org"}

// LinkKind classifies a cleaned URL: "linkedin", "website", or "" (not a contact route).
func LinkKind(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return ""
	}
	host := strings.ToLower(strings.TrimPrefix(p.Hostname(), "www."))
	if host == "linkedin.com" || strings.HasSuffix(host, ".linkedin.com") {
		return "linkedin"
	}
	for _, n := range notContact {
		if strings.HasSuffix(n, ".") { // "scholar.google." matches any country domain
			if strings.HasPrefix(host, n) || strings.Contains(host, "."+n) {
				return ""
			}
		} else if host == n || strings.HasSuffix(host, "."+n) {
			return ""
		}
	}
	return "website"
}
