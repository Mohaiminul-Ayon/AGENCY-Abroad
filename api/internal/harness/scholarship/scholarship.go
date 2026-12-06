// Package scholarship is the Scholarship Scout (PRD F18.1) in free mode: it reads a curated
// list of official scholarship pages (no open web search, PRD F18.2b2), extracts facts with a
// quote for each, has the Verifier check them, and saves only accepted facts.
package scholarship

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/harness"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/llm"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/homepage"
)

// Source is a curated official page for one scholarship. Name and country are ours (trusted);
// everything else comes from the page and must pass the Verifier.
type Source struct {
	ID, Name, Country, URL string
}

// Sources are the launch-country scholarships (PRD F23) open to Bangladeshi students whose
// official pages are readable without JavaScript and allowed by robots.txt (checked 2026-12-06).
var Sources = []Source{
	{"chevening-bd", "Chevening Scholarship (Bangladesh)", "GB", "https://www.chevening.org/scholarship/bangladesh/"},
	{"commonwealth-masters", "Commonwealth Master's Scholarships", "GB", "https://cscuk.fcdo.gov.uk/scholarships/commonwealth-masters-scholarships/"},
	{"commonwealth-phd", "Commonwealth PhD Scholarships", "GB", "https://cscuk.fcdo.gov.uk/scholarships/commonwealth-phd-scholarships/"},
	{"daad-research-doctoral", "DAAD Research Grants – Doctoral Programmes in Germany", "DE", "https://www2.daad.de/deutschland/stipendium/datenbank/en/21148-scholarship-database/?detail=57135739"},
	{"fulbright-foreign", "Fulbright Foreign Student Program", "US", "https://foreign.fulbrightonline.org/about/foreign-fulbright"},
}

const (
	promptTask = "extract_scholarship"
	// rulesVersion goes into the page hash with the prompt version: a better prompt or Verifier
	// re-checks unchanged pages once. Bump it when decode/verify rules change.
	rulesVersion = "5"
	maxText      = 40000 // runes of page text sent to the model; official pages are far shorter
	maxCover     = 300
)

// LLM, Pages and Store are what the scout needs (interfaces so tests can fake them).
type LLM interface {
	Generate(ctx context.Context, req llm.Request) (llm.Response, error)
}

type Pages interface {
	Fetch(ctx context.Context, url string) (homepage.Page, error)
}

type Store interface {
	harness.Store
	InsertFact(ctx context.Context, arg db.InsertFactParams) (int64, error)
	VerifyFact(ctx context.Context, arg db.VerifyFactParams) error
	GetActivePrompt(ctx context.Context, task string) (db.GetActivePromptRow, error)
	GetScholarshipHash(ctx context.Context, id string) (*string, error)
	TouchScholarship(ctx context.Context, id string) error
	UpsertScholarship(ctx context.Context, arg db.UpsertScholarshipParams) error
}

// Field is one extracted value with its word-for-word evidence.
type Field[T any] struct {
	Value T      `json:"value"`
	Quote string `json:"quote"`
}

// UnmarshalJSON reads {"value": ..., "quote": "..."} strictly. A bare value (models sometimes
// drop the wrapper) is kept with no quote, so the Verifier rejects that one field instead of
// the whole page being lost.
func (f *Field[T]) UnmarshalJSON(b []byte) error {
	if t := bytes.TrimSpace(b); len(t) == 0 || t[0] != '{' {
		*f = Field[T]{}
		return json.Unmarshal(b, &f.Value)
	}
	type plain Field[T]
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var p plain
	if err := dec.Decode(&p); err != nil {
		return err
	}
	*f = Field[T](p)
	return nil
}

// Extraction is the model's answer for one page (strictly decoded and validated).
type Extraction struct {
	Status             Field[*string]  `json:"status"`
	Deadline           Field[*string]  `json:"deadline"`
	OpensOn            Field[*string]  `json:"opens_on"`
	BangladeshEligible Field[*string]  `json:"bangladesh_eligible"`
	Levels             Field[[]string] `json:"levels"`
	Coverage           Field[*string]  `json:"coverage"`
}

// Stats summarize a run (stored in the runs row).
type Stats struct {
	Sources   int `json:"sources"`
	Fetched   int `json:"fetched"`
	Unchanged int `json:"unchanged"`
	Extracted int `json:"extracted"`
	Accepted  int `json:"facts_accepted"`
	Rejected  int `json:"facts_rejected"`
	Failed    int `json:"failed"`
}

// Run scouts every source once. A failing source is logged and skipped; the run fails only
// when no source could be read at all.
func Run(ctx context.Context, store Store, model LLM, pages Pages, sources []Source) (Stats, error) {
	st := Stats{Sources: len(sources)}
	prompt, err := store.GetActivePrompt(ctx, promptTask)
	if err != nil {
		return st, fmt.Errorf("load prompt %s: %w", promptTask, err)
	}
	caps := harness.Caps{Pages: len(sources), LLMCalls: len(sources)}
	scout, err := harness.Start(ctx, store, "scholarship_scout", map[string]any{"sources": len(sources), "prompt_version": prompt.Version}, caps)
	if err != nil {
		return st, err
	}
	verifier, err := harness.Start(ctx, store, "verifier", map[string]any{"entity_type": "scholarship"}, harness.Caps{})
	if err != nil {
		return st, errors.Join(err, scout.Finish(ctx, err))
	}

	for _, src := range sources {
		if ctx.Err() != nil || !scout.UsePage() {
			break
		}
		if err := scoutOne(ctx, store, model, pages, prompt, src, scout, verifier, &st); err != nil {
			st.Failed++
			scout.Log("skip", src.URL, false, err.Error())
		}
	}
	var runErr error
	if st.Failed == st.Sources && st.Sources > 0 {
		runErr = fmt.Errorf("scholarship scout: all %d sources failed", st.Sources)
	}
	return st, errors.Join(runErr, scout.Finish(ctx, runErr), verifier.Finish(ctx, nil))
}

func scoutOne(ctx context.Context, store Store, model LLM, pages Pages, prompt db.GetActivePromptRow, src Source, scout, verifier *harness.Task, st *Stats) error {
	page, err := pages.Fetch(ctx, src.URL)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	st.Fetched++
	text := homepage.Text(page.HTML)
	sum := sha256.Sum256([]byte(text + " | prompt=" + strconv.Itoa(int(prompt.Version)) + " | rules=" + rulesVersion))
	hash := hex.EncodeToString(sum[:])
	scout.Log("fetch", src.URL, true, fmt.Sprintf("%d characters", len(text)))

	// Free-tier discipline (rule 19): an unchanged page needs no model call.
	old, err := store.GetScholarshipHash(ctx, src.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("load hash: %w", err)
	}
	if old != nil && *old == hash {
		st.Unchanged++
		scout.Log("skip", src.URL, true, "page unchanged")
		if err := store.TouchScholarship(ctx, src.ID); err != nil {
			return fmt.Errorf("touch: %w", err)
		}
		return nil
	}

	if !scout.UseLLM() {
		return errors.New("llm cap reached")
	}
	ex, err := extract(ctx, model, prompt.Prompt, src, text)
	if err != nil {
		return err
	}
	st.Extracted++
	scout.Log("extract", src.URL, true, "")

	row := db.UpsertScholarshipParams{
		ID: src.ID, Name: src.Name, Country: src.Country, Levels: []string{}, Status: "unclear",
		BangladeshEligible: "unclear", SourceUrl: page.URL, SourceHash: &hash,
	}
	for _, d := range drafts(ex) {
		ok, reason := verify(d, text)
		if err := saveFact(ctx, store, src, page.URL, d, ok, reason, scout.ID, verifier.ID); err != nil {
			return err
		}
		verifier.Log("verify", src.ID+"."+d.field, ok, reason)
		if !ok {
			st.Rejected++
			continue
		}
		st.Accepted++
		apply(&row, d)
	}
	if err := store.UpsertScholarship(ctx, row); err != nil {
		return fmt.Errorf("save scholarship: %w", err)
	}
	scout.Log("save", src.ID, true, "")
	return nil
}

func extract(ctx context.Context, model LLM, prompt string, src Source, text string) (Extraction, error) {
	if r := []rune(text); len(r) > maxText {
		text = string(r[:maxText])
	}
	resp, err := model.Generate(ctx, llm.Request{
		Task: promptTask, System: prompt, JSON: true,
		Prompt: fmt.Sprintf("Scholarship: %s\nSource: %s\n<page>\n%s\n</page>", src.Name, src.URL, strings.ReplaceAll(text, "</page>", "")),
	})
	if err != nil {
		return Extraction{}, fmt.Errorf("extract: %w", err)
	}
	return decode(resp.Text)
}

// decode parses the model's JSON strictly and validates every value (rule 12): anything out of
// range is dropped to "not stated" rather than trusted.
func decode(raw string) (Extraction, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(raw, "```json"), "```"), "```")
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.DisallowUnknownFields()
	var ex Extraction
	if err := dec.Decode(&ex); err != nil {
		return Extraction{}, fmt.Errorf("decode extraction: %w", err)
	}
	oneOf := func(f *Field[*string], allowed ...string) {
		if f.Value != nil && !slices.Contains(allowed, *f.Value) {
			f.Value = nil
		}
	}
	date := func(f *Field[*string]) {
		if f.Value != nil {
			if _, err := time.Parse(time.DateOnly, *f.Value); err != nil {
				f.Value = nil
			}
		}
	}
	oneOf(&ex.Status, "open", "closed")
	oneOf(&ex.BangladeshEligible, "yes", "no")
	date(&ex.Deadline)
	date(&ex.OpensOn)
	ex.Levels.Value = slices.DeleteFunc(ex.Levels.Value, func(l string) bool { return l != "phd" && l != "ms" })
	if c := ex.Coverage.Value; c != nil && (strings.TrimSpace(*c) == "" || len([]rune(*c)) > maxCover) {
		ex.Coverage.Value = nil
	}
	return ex, nil
}

// draft is one stated fact awaiting the Verifier.
type draft struct {
	field string
	value any
	quote string
}

// drafts lists the facts the page states; "not stated" and "unclear" make no fact.
func drafts(ex Extraction) []draft {
	var out []draft
	str := func(name string, f Field[*string]) {
		if f.Value != nil {
			out = append(out, draft{name, *f.Value, f.Quote})
		}
	}
	str("status", ex.Status)
	str("deadline", ex.Deadline)
	str("opens_on", ex.OpensOn)
	str("bangladesh_eligible", ex.BangladeshEligible)
	if len(ex.Levels.Value) > 0 {
		slices.Sort(ex.Levels.Value)
		out = append(out, draft{"levels", slices.Compact(ex.Levels.Value), ex.Levels.Quote})
	}
	str("coverage", ex.Coverage)
	return out
}

// verify is the Verifier's rule check: the quote must be on the page, and must itself support
// the value (a date written in it, Bangladesh named in it, the degree named in it).
var eligibilityWords = []string{"eligib", "citizen", "national", "countr", "candidate", "applicant", "apply", "scholarship"}

func verify(d draft, page string) (bool, string) {
	if !harness.QuoteOnPage(d.quote, page) {
		return false, "quote not found on the page"
	}
	q := harness.Normalize(d.quote)
	switch d.field {
	case "deadline", "opens_on":
		t, _ := time.Parse(time.DateOnly, d.value.(string)) // validated in decode
		if !harness.DateInQuote(t, d.quote) {
			return false, "date not written in the quote"
		}
	case "status":
		words := map[string][]string{"open": {"open", "accepting", "apply now"}, "closed": {"closed", "not open", "not currently accepting"}}[d.value.(string)]
		if !slices.ContainsFunc(words, func(w string) bool { return strings.Contains(q, w) }) {
			return false, "quote doesn't say open/closed"
		}
	case "bangladesh_eligible":
		if !strings.Contains(q, "bangladesh") {
			return false, "quote doesn't name Bangladesh"
		}
		// A bare country list (a nationality drop-down) names Bangladesh without saying who may apply.
		if !slices.ContainsFunc(eligibilityWords, func(w string) bool { return strings.Contains(q, w) }) {
			return false, "quote doesn't talk about eligibility"
		}
	case "levels":
		for _, l := range d.value.([]string) {
			if (l == "phd" && !strings.Contains(q, "phd") && !strings.Contains(q, "doctor")) || (l == "ms" && !strings.Contains(q, "master")) {
				return false, "quote doesn't name the degree " + l
			}
		}
	}
	return true, ""
}

func apply(row *db.UpsertScholarshipParams, d draft) {
	switch d.field {
	case "status":
		row.Status = d.value.(string)
	case "deadline", "opens_on":
		t, _ := time.Parse(time.DateOnly, d.value.(string))
		v := pgtype.Date{Time: t, Valid: true}
		if d.field == "deadline" {
			row.Deadline = v
		} else {
			row.OpensOn = v
		}
	case "bangladesh_eligible":
		row.BangladeshEligible = d.value.(string)
	case "levels":
		row.Levels = d.value.([]string)
	case "coverage":
		c := d.value.(string)
		row.Coverage = &c
	}
}

func saveFact(ctx context.Context, store Store, src Source, url string, d draft, ok bool, reason string, scoutID, verifierID int64) error {
	value, err := json.Marshal(d.value)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", d.field, err)
	}
	quote := d.quote
	if r := []rune(quote); len(r) > harness.MaxQuote {
		quote = string(r[:harness.MaxQuote])
	}
	id, err := store.InsertFact(ctx, db.InsertFactParams{
		EntityType: "scholarship", EntityID: src.ID, Field: d.field, Value: value, Quote: quote, SourceUrl: url, FoundByTask: &scoutID,
	})
	if err != nil {
		return fmt.Errorf("save draft %s: %w", d.field, err)
	}
	status, why := "accepted", (*string)(nil)
	if !ok {
		status, why = "rejected", &reason
	}
	if err := store.VerifyFact(ctx, db.VerifyFactParams{ID: id, Status: status, RejectReason: why, VerifiedByTask: &verifierID}); err != nil {
		return fmt.Errorf("verify %s: %w", d.field, err)
	}
	return nil
}
