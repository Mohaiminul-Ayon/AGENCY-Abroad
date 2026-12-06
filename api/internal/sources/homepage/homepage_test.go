package homepage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmails(t *testing.T) {
	page := `<html><head><script>var x = "spam@tracker.com";</script></head><body>
		<a href="mailto:Ada.Lovelace@CS.TU-Example.de?subject=Hi">mail</a>
		<p>Office: info@tu-example.de</p>
		<p>bo [at] tu-example [dot] de · cy(at)tu-example.de · dee&#64;tu-example.de</p>
		<a href="mailto:%65ve@tu-example.de">e</a></body></html>`
	assert.Equal(t, []string{"ada.lovelace@cs.tu-example.de", "eve@tu-example.de", "info@tu-example.de",
		"bo@tu-example.de", "cy@tu-example.de", "dee@tu-example.de"}, Emails(page))
}

func TestText(t *testing.T) {
	assert.Equal(t, "Deadline: 4 November 2026 & more",
		Text("<style>x{}</style><!-- <b>gtm</b> --><h1>Deadline:</h1>\n <p>4 November\t2026 &amp; more</p><script>alert(1)</script>"))
}

func TestPickEmail(t *testing.T) {
	emails := []string{"info@tu-example.de", "ada.lovelace@cs.tu-example.de", "ada@gmail.com"}
	assert.Equal(t, "ada.lovelace@cs.tu-example.de", PickEmail(emails, "Ada Lovelace", "www.tu-example.de"), "subdomain of the page's site")
	assert.Equal(t, "", PickEmail([]string{"ada@gmail.com"}, "Ada Lovelace", "www.tu-example.de"), "other domain")
	assert.Equal(t, "", PickEmail([]string{"office@tu-example.de", "bo@tu-example.de"}, "Ada Lovelace", "tu-example.de"), "no name match: a staff list, not hers")
	assert.Equal(t, "glavas@uni-wuerzburg.de", PickEmail([]string{"glavas@uni-wuerzburg.de"}, "Goran Glavaš", "www.informatik.uni-wuerzburg.de"))
	assert.Equal(t, "eyke.huellermeier@ifi.lmu.de", PickEmail([]string{"eyke.huellermeier@ifi.lmu.de"}, "Eyke Hüllermeier", "www.lmu.de"))
	assert.Equal(t, "", PickEmail(emails, "Ada Lovelace", "localhost"))
}

func TestSiteAndLinks(t *testing.T) {
	assert.Equal(t, "tu-darmstadt.de", Site("www.informatik.tu-darmstadt.de"))
	assert.Equal(t, "ox.ac.uk", Site("cs.ox.ac.uk"))
	assert.Equal(t, "wenhuchen.github.io", Site("wenhuchen.github.io"), "github.io is a public suffix: each user is their own site")

	assert.Equal(t, "https://cs.example.edu/jane", CleanURL("cs.example.edu/jane"))
	assert.Equal(t, "", CleanURL("javascript:alert(1)"))
	assert.Equal(t, "", CleanURL("ftp://x.example.org"))

	assert.Equal(t, "linkedin", LinkKind("https://www.linkedin.com/in/ada"))
	assert.Equal(t, "linkedin", LinkKind("https://de.linkedin.com/in/ada"))
	assert.Equal(t, "", LinkKind("https://scholar.google.de/citations?user=x"))
	assert.Equal(t, "", LinkKind("https://x.com/ada"))
	assert.Equal(t, "website", LinkKind("https://x.company.de/ada"), "x.com rule must not catch other hosts")
	assert.Equal(t, "website", LinkKind("https://wenhuchen.github.io"))
}

func TestRobotsAllows(t *testing.T) {
	body := `User-agent: *
Disallow: /private/
Disallow: /*.pdf$
Allow: /private/public

User-agent: AgentAbroadBot
User-agent: other
Disallow: /blocked-for-us`
	assert.True(t, robotsAllows(body, "/~ada/"), "our own group applies, not *")
	assert.False(t, robotsAllows(body, "/blocked-for-us/page"))
	assert.True(t, robotsAllows(body, "/private/"), "our group has no such rule")

	star := "User-agent: *\nDisallow: /private/\nAllow: /private/public\nDisallow: /*.pdf$\n"
	assert.False(t, robotsAllows(star, "/private/x"))
	assert.True(t, robotsAllows(star, "/private/public/x"), "longest match wins")
	assert.False(t, robotsAllows(star, "/cv.pdf"))
	assert.True(t, robotsAllows(star, "/cv.pdf.html"))
	assert.True(t, robotsAllows("User-agent: *\nDisallow:\n", "/x"))
	assert.False(t, robotsAllows("User-agent: *\nDisallow: /\n", "/x"))
}

func TestFetch(t *testing.T) {
	robots := "User-agent: *\nDisallow: /secret\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, UserAgent, r.Header.Get("User-Agent"))
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte(robots))
		case "/ada":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<p>ada@example.edu</p>"))
		case "/cv":
			w.Header().Set("Content-Type", "application/pdf")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	f := New()
	ctx := context.Background()

	p, err := f.Fetch(ctx, srv.URL+"/ada")
	require.NoError(t, err)
	assert.Equal(t, srv.URL+"/ada", p.URL)
	assert.Contains(t, p.HTML, "ada@example.edu")

	_, err = f.Fetch(ctx, srv.URL+"/secret/x")
	assert.ErrorIs(t, err, ErrDisallowed)
	_, err = f.Fetch(ctx, srv.URL+"/cv")
	assert.ErrorContains(t, err, "not html")
	_, err = f.Fetch(ctx, "javascript:alert(1)")
	assert.Error(t, err)

	robots = ""
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html")
	})
	_, err = f.Fetch(ctx, srv.URL+"/ada")
	assert.ErrorIs(t, err, ErrDisallowed, "unreachable robots.txt means don't fetch")
}
