package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/match"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/csrankings"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/homepage"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/openalex"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/orcid"
)

// Scholar is the part of OpenAlex the matcher needs (an interface so tests can fake it).
type Scholar interface {
	SearchTopics(ctx context.Context, query string, n int) ([]openalex.Topic, error)
	Authors(ctx context.Context, q openalex.AuthorQuery) ([]openalex.Author, error)
	RecentWorks(ctx context.Context, authorIDs []string, since time.Time, perPage int) ([]openalex.Work, error)
	WorkByDOI(ctx context.Context, doi string) (openalex.Work, error)
	AuthorByORCID(ctx context.Context, orcid string) (openalex.Author, error)
	AuthorsByORCID(ctx context.Context, orcids []string) ([]openalex.Author, error)
	InstitutionHomepages(ctx context.Context, ids []string) (map[string]string, error)
}

// Profiles reads a researcher's own links (orcid.Client).
type Profiles interface {
	ResearcherURLs(ctx context.Context, id string) ([]orcid.Link, error)
}

// Pages fetches homepages, respecting robots.txt (homepage.Fetcher).
type Pages interface {
	Fetch(ctx context.Context, url string) (homepage.Page, error)
}

// Embedder turns texts into vectors (llm.Embedder).
type Embedder interface {
	Embed(ctx context.Context, task string, texts []string) ([][]float32, error)
}

// JobRunner writes a runs row around a job (observe.Recorder).
type JobRunner interface {
	RunJob(ctx context.Context, kind string, fn func(ctx context.Context) (map[string]any, error)) error
}

// ErrMatchingDisabled means the server has no embedding provider configured.
var ErrMatchingDisabled = errors.New("professor matching is not configured")

// WithMatching enables the professor tools. runs may be nil.
func (s *Service) WithMatching(sch Scholar, emb Embedder, runs JobRunner) *Service {
	s.scholar, s.embed, s.runs = sch, emb, runs
	return s
}

// WithContacts enables contact lookup (ORCID links, homepage emails). Without it only
// CSRankings homepages count as a contact route.
func (s *Service) WithContacts(p Profiles, pg Pages) *Service {
	s.profiles, s.pages = p, pg
	return s
}

// Tunables for candidate discovery (PRD F9: active researchers in the user's countries).
const (
	maxTopicQueries  = 5
	topicsPerQuery   = 2
	candidatePool    = 50
	maxCandidates    = 40
	minWorks         = 15
	minHIndex        = 8
	worksBatch       = 20
	worksPage        = 100 // OpenAlex max per request
	papersPerProf    = 5
	professorFresh   = 7 * 24 * time.Hour
	maxUserPapers    = 20
	defaultListLimit = 20
	csrActiveYears   = 2 // CSRankings faculty need a top-venue paper this year or in the last two
	contactWorkers   = 8
	contactBudget    = 45 * time.Second // the whole contact phase; slow sites just give no email
	maxLinks         = 3
	contactsFresh    = 30 * 24 * time.Hour // PRD F17.5: 30-day refresh of homepage data
)

// Link is a way to reach a professor besides email, with where it came from (rule 3).
type Link struct {
	Kind      string `json:"kind"` // website | linkedin
	URL       string `json:"url"`
	SourceURL string `json:"source_url"`
}

// contactInfo is what the contact phase found for one professor.
type contactInfo struct {
	email, emailSource *string
	links              []Link
	failed             bool
}

// candidate is a researcher to (re)embed, plus what CSRankings adds when it was the source.
type candidate struct {
	openalex.Author
	Homepage   *string
	CSRankings bool
}

// Topic and Paper are what the UI shows for a professor (decoded from jsonb columns).
type Topic struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Paper struct {
	Title string `json:"title"`
	Year  int    `json:"year"`
	URL   string `json:"url"`
}

// FindResult summarizes a refresh.
type FindResult struct {
	Candidates   int `json:"candidates"`
	Updated      int `json:"updated"`
	Papers       int `json:"papers"`
	SkippedLinks int `json:"skipped_links"`
	Emails       int `json:"emails"`         // emails found on official university pages
	ContactFails int `json:"contact_errors"` // ORCID / homepage lookups that failed (logged in runs)
}

// FindProfessors refreshes the caller's matches: resolves their paper links, embeds their
// profile, finds active researchers on their topics in their countries, and embeds anyone
// new or stale. Researchers are shared across users; a refresh is logged but not undoable.
func (s *Service) FindProfessors(ctx context.Context, call Call) (FindResult, error) {
	if s.scholar == nil || s.embed == nil {
		return FindResult{}, ErrMatchingDisabled
	}
	p, err := s.GetProfile(ctx, call)
	if err != nil {
		return FindResult{}, err
	}
	var res FindResult
	job := func(ctx context.Context) (map[string]any, error) {
		var err error
		res, err = s.findProfessors(ctx, call, p)
		return map[string]any{"candidates": res.Candidates, "updated": res.Updated, "papers": res.Papers,
			"emails": res.Emails, "contact_errors": res.ContactFails}, err
	}
	if s.runs != nil {
		err = s.runs.RunJob(ctx, "match", job)
	} else {
		_, err = job(ctx)
	}
	if err != nil {
		return FindResult{}, err
	}
	return res, logActivity(ctx, s.store, call, "find_professors", res, nil)
}

func (s *Service) findProfessors(ctx context.Context, call Call, p db.Profile) (FindResult, error) {
	var res FindResult
	now := time.Now()

	papers, skipped := s.resolvePapers(ctx, p.PaperLinks, now)
	res.Papers, res.SkippedLinks = len(papers), skipped
	if err := s.store.InTx(ctx, func(q db.Querier) error {
		if err := q.DeleteUserPapers(ctx, call.UserID); err != nil {
			return fmt.Errorf("clear user papers: %w", err)
		}
		for _, w := range papers {
			if err := q.InsertUserPaper(ctx, db.InsertUserPaperParams{
				UserID: call.UserID, OpenalexID: w.ID, Doi: strPtr(w.DOI), Title: w.Title,
				Year: int32Ptr(w.Year), Abstract: w.Abstract, SourceUrl: workURL(w),
			}); err != nil {
				return fmt.Errorf("save user paper %s: %w", w.ID, err)
			}
		}
		return nil
	}); err != nil {
		return res, err
	}

	if err := s.embedProfile(ctx, call.UserID, p, papers); err != nil {
		return res, err
	}

	// CSE users with areas get CSRankings' curated faculty (PRD F17); everyone else, or an
	// empty CSRankings result, falls back to the OpenAlex topic search.
	var candidates []candidate
	if len(p.Areas) > 0 {
		var err error
		if candidates, err = s.csrankingsCandidates(ctx, p, now); err != nil {
			return res, err
		}
	}
	if len(candidates) == 0 {
		topicIDs, err := s.topicsFor(ctx, p)
		if err != nil {
			return res, err
		}
		authors, err := s.scholar.Authors(ctx, openalex.AuthorQuery{
			TopicIDs: topicIDs, Countries: p.Countries, MinWorks: minWorks, PerPage: candidatePool,
		})
		if err != nil {
			return res, err
		}
		for _, a := range activeResearchers(authors, p.Countries, now) {
			candidates = append(candidates, candidate{Author: a})
		}
	}
	res.Candidates = len(candidates)
	var err error
	if res.Updated, res.Emails, res.ContactFails, err = s.refreshProfessors(ctx, candidates, p.Countries, now); err != nil {
		return res, err
	}
	// The list ranks only what this search found, so other users' searches don't leak in.
	ids := make([]string, len(candidates))
	for i, c := range candidates {
		ids[i] = c.ID
	}
	return res, s.store.InTx(ctx, func(q db.Querier) error {
		if err := q.DeleteProfessorMatches(ctx, call.UserID); err != nil {
			return fmt.Errorf("clear professor matches: %w", err)
		}
		if err := q.InsertProfessorMatches(ctx, db.InsertProfessorMatchesParams{UserID: call.UserID, Ids: ids}); err != nil {
			return fmt.Errorf("save professor matches: %w", err)
		}
		return nil
	})
}

var (
	doiLinkRe   = regexp.MustCompile(`(?i)^(?:https?://(?:dx\.)?doi\.org/)?(10\.\d{4,9}/\S+)$`)
	orcidLinkRe = regexp.MustCompile(`^(?:https?://(?:www\.)?orcid\.org/)?(\d{4}-\d{4}-\d{4}-\d{3}[\dX])$`)
)

// resolvePapers looks up DOI and ORCID links on OpenAlex. Google Scholar links are skipped:
// the PRD forbids scraping Scholar. A failed lookup skips that link, not the whole refresh.
func (s *Service) resolvePapers(ctx context.Context, links []string, now time.Time) ([]openalex.Work, int) {
	var out []openalex.Work
	skipped := 0
	seen := map[string]bool{}
	add := func(w openalex.Work) {
		if w.ID != "" && w.Title != "" && !seen[w.ID] && len(out) < maxUserPapers {
			seen[w.ID] = true
			out = append(out, w)
		}
	}
	for _, l := range links {
		switch {
		case doiLinkRe.MatchString(l):
			w, err := s.scholar.WorkByDOI(ctx, doiLinkRe.FindStringSubmatch(l)[1])
			if err != nil {
				skipped++
				continue
			}
			add(w)
		case orcidLinkRe.MatchString(l):
			a, err := s.scholar.AuthorByORCID(ctx, orcidLinkRe.FindStringSubmatch(l)[1])
			if err != nil {
				skipped++
				continue
			}
			works, err := s.scholar.RecentWorks(ctx, []string{a.ID}, now.AddDate(-6, 0, 0), 10)
			if err != nil {
				skipped++
				continue
			}
			for _, w := range works {
				add(w)
			}
		default:
			skipped++
		}
	}
	return out, skipped
}

func (s *Service) embedProfile(ctx context.Context, userID string, p db.Profile, papers []openalex.Work) error {
	mp := make([]match.Paper, len(papers))
	for i, w := range papers {
		mp[i] = match.Paper{Title: w.Title, Abstract: w.Abstract}
	}
	interests := append(slices.Clone(p.Interests), csrankings.AreaNames(p.Areas)...)
	text := match.ProfileText(p.Department, interests, mp)
	hash := match.Hash(text)
	if old, err := s.store.GetProfileEmbeddingHash(ctx, userID); err == nil && old == hash {
		return nil
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("load profile embedding hash: %w", err)
	}
	vecs, err := s.embed.Embed(ctx, "embed_profile", []string{text})
	if err != nil {
		return err
	}
	if err := s.store.UpsertProfileEmbedding(ctx, db.UpsertProfileEmbeddingParams{
		UserID: userID, Embedding: pgvector.NewVector(vecs[0]), InputHash: hash,
	}); err != nil {
		return fmt.Errorf("save profile embedding: %w", err)
	}
	return nil
}

// csrankingsCandidates picks faculty in the user's countries with recent papers in the user's
// areas, then resolves them on OpenAlex by ORCID in one request (never by name: PRD F17.6).
// CSRankings' affiliation wins over OpenAlex's, which lags when people move.
func (s *Service) csrankingsCandidates(ctx context.Context, p db.Profile, now time.Time) ([]candidate, error) {
	rows, err := s.store.CSRankingsCandidates(ctx, db.CSRankingsCandidatesParams{
		Areas: p.Areas, Countries: p.Countries, SinceYear: int32(now.Year() - csrActiveYears), Lim: maxCandidates, // #nosec G115 -- a year
	})
	if err != nil {
		return nil, fmt.Errorf("load csrankings candidates: %w", err)
	}
	orcids := make([]string, len(rows))
	for i, r := range rows {
		orcids[i] = r.Orcid
	}
	authors, err := s.scholar.AuthorsByORCID(ctx, orcids)
	if err != nil {
		return nil, err
	}
	// OpenAlex splits some people into several profiles sharing one ORCID; the main one has the most works.
	byORCID := map[string]openalex.Author{}
	for _, a := range authors {
		if old, ok := byORCID[a.ORCID]; !ok || a.WorksCount > old.WorksCount {
			byORCID[a.ORCID] = a
		}
	}
	out := make([]candidate, 0, len(rows))
	for _, r := range rows {
		a, ok := byORCID[r.Orcid]
		if !ok {
			continue
		}
		delete(byORCID, r.Orcid) // a few people are listed under two names with one ORCID
		a.Institutions = append([]openalex.Institution{{Name: r.Affiliation, CountryCode: r.Country}}, a.Institutions...)
		out = append(out, candidate{Author: a, Homepage: r.Homepage, CSRankings: true})
	}
	return out, nil
}

// topicsFor maps interests (or the department when interests were skipped) to OpenAlex topics.
func (s *Service) topicsFor(ctx context.Context, p db.Profile) ([]string, error) {
	queries := p.Interests
	if len(queries) == 0 {
		queries = []string{p.Department}
	}
	var ids []string
	for _, q := range queries[:min(len(queries), maxTopicQueries)] {
		topics, err := s.scholar.SearchTopics(ctx, q, topicsPerQuery)
		if err != nil {
			return nil, err
		}
		for _, t := range topics {
			if !slices.Contains(ids, t.ID) {
				ids = append(ids, t.ID)
			}
		}
	}
	return ids, nil
}

// activeResearchers keeps likely supervisors: enough output, published this year or last,
// and currently at an institution in one of the target countries.
func activeResearchers(authors []openalex.Author, countries []string, now time.Time) []openalex.Author {
	var out []openalex.Author
	for _, a := range authors {
		if a.HIndex < minHIndex || a.LastActive < now.Year()-1 || pickInstitution(a, countries).Name == "" {
			continue
		}
		out = append(out, a)
		if len(out) == maxCandidates {
			break
		}
	}
	return out
}

func pickInstitution(a openalex.Author, countries []string) openalex.Institution {
	for _, i := range a.Institutions {
		if slices.Contains(countries, i.CountryCode) {
			return i
		}
	}
	return openalex.Institution{}
}

// refreshProfessors fetches recent papers and contacts for candidates not verified in the last
// week, embeds those whose text changed, and saves them. Returns how many were (re)embedded,
// how many emails were found and how many contact lookups failed.
func (s *Service) refreshProfessors(ctx context.Context, cands []candidate, countries []string, now time.Time) (updated, emails, fails int, err error) {
	ids := make([]string, len(cands))
	for i, a := range cands {
		ids[i] = a.ID
	}
	known, err := s.store.ProfessorHashes(ctx, ids)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("load professor hashes: %w", err)
	}
	stored := map[string]db.ProfessorHashesRow{}
	for _, k := range known {
		stored[k.OpenalexID] = k
	}
	var stale []candidate
	for _, a := range cands {
		// No saved papers usually means a past fetch was crowded out (below): retry now, not in a week.
		if k, ok := stored[a.ID]; !ok || now.Sub(k.LastVerified) > professorFresh || k.NoPapers {
			stale = append(stale, a)
		}
	}

	works := map[string][]openalex.Work{}
	since := now.AddDate(-2, 0, 0)
	for start := 0; start < len(stale); start += worksBatch {
		batch := stale[start:min(start+worksBatch, len(stale))]
		bids := make([]string, len(batch))
		for i, a := range batch {
			bids[i] = a.ID
		}
		ws, err := s.scholar.RecentWorks(ctx, bids, since, worksPage)
		if err != nil {
			return 0, 0, 0, err
		}
		for _, w := range ws {
			for _, aid := range w.Authors {
				if slices.Contains(bids, aid) && len(works[aid]) < papersPerProf {
					works[aid] = append(works[aid], w)
				}
			}
		}
		// A full page is the newest 100 papers of the whole batch: prolific co-authors can fill it
		// and crowd others out entirely. Fetch anyone short of papers on their own.
		if len(ws) < worksPage {
			continue
		}
		for _, id := range bids {
			if len(works[id]) >= papersPerProf {
				continue
			}
			own, err := s.scholar.RecentWorks(ctx, []string{id}, since, papersPerProf)
			if err != nil {
				return 0, 0, 0, err
			}
			works[id] = own[:min(len(own), papersPerProf)]
		}
	}

	var toEmbed []pendingProfessor
	var unchanged []string
	for _, a := range stale {
		params, text, err := professorParams(a, works[a.ID], countries)
		if err != nil {
			return 0, 0, 0, err
		}
		if k, ok := stored[a.ID]; ok && k.ContentHash == params.ContentHash {
			unchanged = append(unchanged, a.ID)
			continue
		}
		toEmbed = append(toEmbed, pendingProfessor{params, text})
	}
	if len(unchanged) > 0 {
		if err := s.store.TouchProfessors(ctx, unchanged); err != nil {
			return 0, 0, 0, fmt.Errorf("touch professors: %w", err)
		}
	}
	if len(toEmbed) > 0 {
		if err := s.embedAndSave(ctx, toEmbed); err != nil {
			return 0, 0, 0, err
		}
	}
	// After the upserts, so every row exists. Stale professors, and any whose contacts were never
	// checked (saved before contacts existed) or are a month old, get a contact lookup.
	var recheck []candidate
	for _, a := range cands {
		k, ok := stored[a.ID]
		if !ok || slices.ContainsFunc(stale, func(c candidate) bool { return c.ID == a.ID }) ||
			k.ContactsCheckedAt == nil || now.Sub(*k.ContactsCheckedAt) > contactsFresh {
			recheck = append(recheck, a)
		}
	}
	found := s.findContacts(ctx, recheck)
	for _, a := range recheck {
		c := found[a.ID]
		if c.email != nil {
			emails++
		}
		if c.failed {
			fails++
		}
		if c.links == nil {
			c.links = []Link{} // "[]", never null: the list's contact filter compares with '[]'
		}
		links, err := json.Marshal(c.links)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("marshal links: %w", err)
		}
		if err := s.store.SetProfessorContacts(ctx, db.SetProfessorContactsParams{
			OpenalexID: a.ID, Email: c.email, EmailSourceUrl: c.emailSource, Links: links,
		}); err != nil {
			return 0, 0, 0, fmt.Errorf("save contacts for %s: %w", a.ID, err)
		}
	}
	return len(toEmbed), emails, fails, nil
}

type pendingProfessor struct {
	params db.UpsertProfessorParams
	text   string
}

func (s *Service) embedAndSave(ctx context.Context, toEmbed []pendingProfessor) error {
	texts := make([]string, len(toEmbed))
	for i, p := range toEmbed {
		texts[i] = p.text
	}
	vecs, err := s.embed.Embed(ctx, "embed_professor", texts)
	if err != nil {
		return err
	}
	for i, p := range toEmbed {
		v := pgvector.NewVector(vecs[i])
		p.params.Embedding = &v
		if err := s.store.UpsertProfessor(ctx, p.params); err != nil {
			return fmt.Errorf("save professor %s: %w", p.params.OpenalexID, err)
		}
	}
	return nil
}

func professorParams(c candidate, works []openalex.Work, countries []string) (db.UpsertProfessorParams, string, error) {
	a := c.Author
	inst := pickInstitution(a, countries)
	topics := make([]Topic, 0, 5)
	names := make([]string, 0, 5)
	for _, t := range a.Topics[:min(len(a.Topics), 5)] {
		topics = append(topics, Topic{ID: t.ID, Name: t.Name})
		names = append(names, t.Name)
	}
	papers := make([]Paper, 0, len(works))
	mp := make([]match.Paper, 0, len(works))
	for _, w := range works {
		papers = append(papers, Paper{Title: w.Title, Year: w.Year, URL: workURL(w)})
		mp = append(mp, match.Paper{Title: w.Title, Abstract: w.Abstract})
	}
	text := match.ProfessorText(names, mp)
	topicsJSON, err := json.Marshal(topics)
	if err != nil {
		return db.UpsertProfessorParams{}, "", fmt.Errorf("marshal topics: %w", err)
	}
	papersJSON, err := json.Marshal(papers)
	if err != nil {
		return db.UpsertProfessorParams{}, "", fmt.Errorf("marshal papers: %w", err)
	}
	return db.UpsertProfessorParams{
		OpenalexID: a.ID, Orcid: strPtr(a.ORCID), Name: a.Name, Institution: inst.Name,
		InstitutionID: strPtr(inst.ID), Country: inst.CountryCode,
		WorksCount: int32(min(a.WorksCount, 1<<30)), CitedByCount: int32(min(a.CitedBy, 1<<30)), // #nosec G115 -- clamped
		HIndex: int32(min(a.HIndex, 1<<30)), LastActiveYear: int32Ptr(a.LastActive), // #nosec G115
		Topics: topicsJSON, LatestPapers: papersJSON, ContentHash: match.Hash(text),
		SourceUrl: openalex.URL(a.ID), Homepage: c.Homepage, Csrankings: c.CSRankings,
	}, text, nil
}

// ListInput filters the ranked list.
type ListInput struct {
	Country string `json:"country" validate:"omitempty,iso3166_1_alpha2"`
	Limit   int    `json:"limit" validate:"omitempty,min=1,max=50"`
}

// ProfessorMatch is one ranked researcher. Grant and open position are not known yet, so they
// are never invented (rules 3, 4): the UI shows them as unclear. Email comes only from an
// official university page, with its source (rule 7).
type ProfessorMatch struct {
	OpenalexID     string  `json:"openalex_id"`
	Name           string  `json:"name"`
	ORCID          *string `json:"orcid"`
	Institution    string  `json:"institution"`
	Country        string  `json:"country"`
	WorksCount     int32   `json:"works_count"`
	CitedByCount   int32   `json:"cited_by_count"`
	HIndex         int32   `json:"h_index"`
	LastActiveYear *int32  `json:"last_active_year"`
	Topics         []Topic `json:"topics"`
	Papers         []Paper `json:"papers"`
	Match          int     `json:"match"`
	MyVote         *string `json:"my_vote"`
	SourceURL      string  `json:"source_url"`
	Homepage       *string `json:"homepage"`
	CSRankings     bool    `json:"csrankings"` // credit CSRankings in the source line (CC BY)
	Email          *string `json:"email"`
	EmailSourceURL *string `json:"email_source_url"`
	Links          []Link  `json:"links"`
	// StatsIncomplete: OpenAlex lists fewer papers than this person has in top venues alone
	// (per CSRankings), so its profile is a split fragment and h-index/papers are too low.
	StatsIncomplete bool      `json:"stats_incomplete"`
	LastVerified    time.Time `json:"last_verified"`
}

// ProfessorList is the ranked list; NeedsRefresh means the user has never run a search.
type ProfessorList struct {
	Items        []ProfessorMatch `json:"items"`
	NeedsRefresh bool             `json:"needs_refresh"`
}

// ListProfessors ranks the researchers the caller's last search found, by similarity to their
// profile. Only researchers with a way to contact them are listed.
func (s *Service) ListProfessors(ctx context.Context, call Call, in ListInput) (ProfessorList, error) {
	in.Country = strings.ToUpper(strings.TrimSpace(in.Country))
	if err := s.check(in); err != nil {
		return ProfessorList{}, err
	}
	p, err := s.GetProfile(ctx, call)
	if err != nil {
		return ProfessorList{}, err
	}
	out := ProfessorList{Items: []ProfessorMatch{}}
	if _, err := s.store.GetProfileEmbeddingHash(ctx, call.UserID); errors.Is(err, pgx.ErrNoRows) {
		out.NeedsRefresh = true
		return out, nil
	} else if err != nil {
		return out, fmt.Errorf("load profile embedding: %w", err)
	}
	countries := p.Countries
	if in.Country != "" {
		countries = []string{in.Country}
	}
	limit := in.Limit
	if limit == 0 {
		limit = defaultListLimit
	}
	rows, err := s.store.ListProfessorMatches(ctx, db.ListProfessorMatchesParams{
		UserID: call.UserID, Countries: countries, Lim: int32(limit), // #nosec G115 -- validated ≤ 50
	})
	if err != nil {
		return out, fmt.Errorf("list professor matches: %w", err)
	}
	for _, r := range rows {
		m := ProfessorMatch{
			OpenalexID: r.OpenalexID, Name: r.Name, ORCID: r.Orcid, Institution: r.Institution,
			Country: r.Country, WorksCount: r.WorksCount, CitedByCount: r.CitedByCount, HIndex: r.HIndex,
			LastActiveYear: r.LastActiveYear, Match: match.Percent(r.Score), MyVote: r.MyVote,
			SourceURL: r.SourceUrl, Homepage: r.Homepage, CSRankings: r.Csrankings, LastVerified: r.LastVerified,
			Email: r.Email, EmailSourceURL: r.EmailSourceUrl, Links: []Link{},
			// CSRankings counts each paper as 1/authors; CS papers have 2+ authors, so its real
			// top-venue paper count is at least twice that. Fewer works on OpenAlex = a split profile.
			StatsIncomplete: r.Csrankings && float64(r.WorksCount) < 2*r.TopVenuePapers,
			Topics:          []Topic{}, Papers: []Paper{},
		}
		if err := json.Unmarshal(r.Links, &m.Links); err != nil {
			return out, fmt.Errorf("decode links for %s: %w", r.OpenalexID, err)
		}
		if err := json.Unmarshal(r.Topics, &m.Topics); err != nil {
			return out, fmt.Errorf("decode topics for %s: %w", r.OpenalexID, err)
		}
		if err := json.Unmarshal(r.LatestPapers, &m.Papers); err != nil {
			return out, fmt.Errorf("decode papers for %s: %w", r.OpenalexID, err)
		}
		out.Items = append(out.Items, m)
	}
	return out, nil
}

// VoteInput is a 👍/👎 on a match; "none" clears the vote.
type VoteInput struct {
	Kind string `json:"kind" validate:"required,oneof=up down none"`
}

type voteUndo struct {
	ProfessorID string `json:"professor_id"`
	Previous    string `json:"previous"` // "" = no vote
}

var professorIDRe = regexp.MustCompile(`^A\d{1,20}$`)

// RateProfessor records match feedback (PRD F16 "match quality"); undoable.
func (s *Service) RateProfessor(ctx context.Context, call Call, professorID string, in VoteInput) error {
	if err := s.check(in); err != nil {
		return err
	}
	if !professorIDRe.MatchString(professorID) {
		return &ValidationError{Msg: "invalid professor id"}
	}
	return s.store.InTx(ctx, func(q db.Querier) error {
		exists, err := q.ProfessorExists(ctx, professorID)
		if err != nil {
			return fmt.Errorf("check professor %s: %w", professorID, err)
		}
		if !exists {
			return ErrNotFound
		}
		prev, err := q.GetVote(ctx, db.GetVoteParams{UserID: call.UserID, TargetType: "match", TargetID: professorID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("load vote: %w", err)
		}
		next := in.Kind
		if next == "none" {
			next = ""
		}
		if prev == next {
			return nil
		}
		if err := setVote(ctx, q, call.UserID, professorID, next); err != nil {
			return err
		}
		return logActivity(ctx, q, call, "rate_professor",
			map[string]string{"professor_id": professorID, "kind": in.Kind}, voteUndo{ProfessorID: professorID, Previous: prev})
	})
}

func setVote(ctx context.Context, q db.Querier, userID, professorID, kind string) error {
	if err := q.DeleteVote(ctx, db.DeleteVoteParams{UserID: userID, TargetType: "match", TargetID: professorID}); err != nil {
		return fmt.Errorf("clear vote: %w", err)
	}
	if kind == "" {
		return nil
	}
	if err := q.InsertFeedback(ctx, db.InsertFeedbackParams{UserID: userID, TargetType: "match", TargetID: professorID, Kind: kind}); err != nil {
		return fmt.Errorf("save vote: %w", err)
	}
	return nil
}

func undoVote(ctx context.Context, q db.Querier, userID string, raw json.RawMessage) error {
	var u voteUndo
	if err := json.Unmarshal(raw, &u); err != nil {
		return fmt.Errorf("decode vote undo payload: %w", err)
	}
	return setVote(ctx, q, userID, u.ProfessorID, u.Previous)
}

func workURL(w openalex.Work) string {
	if w.DOI != "" {
		return "https://doi.org/" + w.DOI
	}
	return openalex.URL(w.ID)
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func int32Ptr(n int) *int32 {
	if n == 0 {
		return nil
	}
	v := int32(min(n, 1<<30)) // #nosec G115 -- clamped
	return &v
}
