package harness

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MaxQuote bounds a fact's evidence: a quote is a sentence or two, never a whole page.
// MinWords stops fishing: a single word ("Bangladesh") is on many pages (a country drop-down)
// without meaning anything, so a quote needs MinWords words and every "..." piece at least two
// (list items like "child allowance" are short but real).
const (
	MaxQuote = 400
	MinWords = 3
)

var quoteFold = strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`, "–", "-", "—", "-", " ", " ")

// Normalize lower-cases text, unifies quotes and dashes, and collapses whitespace, so a quote
// copied from a page matches the page text however the page formatted it.
func Normalize(s string) string {
	return strings.Join(strings.Fields(quoteFold.Replace(strings.ToLower(s))), " ")
}

var ellipsis = regexp.MustCompile(`\s*(?:\.\.\.|…|\[\.\.\.\])\s*`)

// QuoteOnPage reports whether quote is non-empty, short, and appears in the page text. This is
// the Verifier's core check: a model can invent a value, but not a sentence that isn't there.
// A quote shortened with "..." passes only if every piece is on the page, in order.
func QuoteOnPage(quote, page string) bool {
	if Normalize(quote) == "" || len([]rune(quote)) > MaxQuote {
		return false
	}
	p := Normalize(page)
	at, words := 0, 0
	for _, piece := range ellipsis.Split(quote, -1) {
		piece = Normalize(piece)
		if piece == "" {
			continue
		}
		n := len(strings.Fields(piece))
		if n < 2 {
			return false
		}
		i := strings.Index(p[at:], piece)
		if i < 0 {
			return false
		}
		at += i + len(piece)
		words += n
	}
	return words >= MinWords
}

var (
	months = map[string]time.Month{}
	dmyRe  = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th)?\s+([a-z]{3,9})\.?,?\s+(\d{4})\b`)
	mdyRe  = regexp.MustCompile(`(?i)\b([a-z]{3,9})\.?\s+(\d{1,2})(?:st|nd|rd|th)?,?\s+(\d{4})\b`)
	isoRe  = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	dotRe  = regexp.MustCompile(`\b(\d{1,2})\.(\d{1,2})\.(\d{4})\b`) // German style 04.11.2026
)

func init() {
	for m := time.January; m <= time.December; m++ {
		months[strings.ToLower(m.String())] = m
		months[strings.ToLower(m.String()[:3])] = m
	}
	months["sept"] = time.September
}

// DateInQuote reports whether the quote writes this exact date (day, month and year), in any
// common form: "4 November 2026", "November 4th, 2026", "2026-11-04", "04.11.2026".
func DateInQuote(d time.Time, quote string) bool {
	for _, got := range DatesIn(quote) {
		if got.Equal(d) {
			return true
		}
	}
	return false
}

// DatesIn lists the full dates written in s.
func DatesIn(s string) []time.Time {
	var out []time.Time
	add := func(y, m, d int) {
		t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		if m >= 1 && m <= 12 && t.Day() == d { // rejects 31 February and the like
			out = append(out, t)
		}
	}
	for _, g := range dmyRe.FindAllStringSubmatch(s, -1) {
		if m, ok := months[strings.ToLower(g[2])]; ok {
			add(atoi(g[3]), int(m), atoi(g[1]))
		}
	}
	for _, g := range mdyRe.FindAllStringSubmatch(s, -1) {
		if m, ok := months[strings.ToLower(g[1])]; ok {
			add(atoi(g[3]), int(m), atoi(g[2]))
		}
	}
	for _, g := range isoRe.FindAllStringSubmatch(s, -1) {
		add(atoi(g[1]), atoi(g[2]), atoi(g[3]))
	}
	for _, g := range dotRe.FindAllStringSubmatch(s, -1) {
		add(atoi(g[3]), atoi(g[2]), atoi(g[1]))
	}
	return out
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s) // regexes only pass digits
	return n
}
