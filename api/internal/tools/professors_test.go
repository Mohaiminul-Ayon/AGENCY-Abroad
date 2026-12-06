package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db/dbtest"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/llm"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/homepage"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/openalex"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/orcid"
)

// fakeScholar serves canned OpenAlex data and counts calls.
type fakeScholar struct {
	authors     []openalex.Author
	works       []openalex.Work
	authorsErr  error
	worksCalls  int
	orcidCalls  int
	authorQuery openalex.AuthorQuery
}

func (f *fakeScholar) SearchTopics(_ context.Context, q string, _ int) ([]openalex.Topic, error) {
	return []openalex.Topic{{ID: "T-" + q, Name: q}, {ID: "T-shared", Name: "shared"}}, nil
}

func (f *fakeScholar) Authors(_ context.Context, q openalex.AuthorQuery) ([]openalex.Author, error) {
	f.authorQuery = q
	return f.authors, f.authorsErr
}

// RecentWorks returns works by any of the authors, in list order (newest first), at most perPage.
func (f *fakeScholar) RecentWorks(_ context.Context, ids []string, _ time.Time, perPage int) ([]openalex.Work, error) {
	f.worksCalls++
	var out []openalex.Work
	for _, w := range f.works {
		if len(out) == perPage {
			break
		}
		if slices.ContainsFunc(w.Authors, func(a string) bool { return slices.Contains(ids, a) }) {
			out = append(out, w)
		}
	}
	return out, nil
}

func (f *fakeScholar) AuthorsByORCID(_ context.Context, orcids []string) ([]openalex.Author, error) {
	f.orcidCalls++
	var out []openalex.Author
	for _, a := range f.authors {
		if a.ORCID != "" && slices.Contains(orcids, a.ORCID) {
			out = append(out, a)
		}
	}
	return out, nil
}

func (f *fakeScholar) WorkByDOI(_ context.Context, doi string) (openalex.Work, error) {
	if doi == "10.1000/missing" {
		return openalex.Work{}, errors.New("404")
	}
	return openalex.Work{ID: "W-mine", DOI: doi, Title: "My tokenizer paper", Year: 2025, Abstract: "Tokenizers for Bangla."}, nil
}

func (f *fakeScholar) AuthorByORCID(_ context.Context, _ string) (openalex.Author, error) {
	return openalex.Author{ID: "A-me"}, nil
}

func (f *fakeScholar) InstitutionHomepages(_ context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	if slices.Contains(ids, "I1") {
		out["I1"] = "https://www.tu-example.de"
	}
	return out, nil
}

// fakeProfiles serves ORCID links; fakePages serves homepages.
type fakeProfiles map[string][]orcid.Link

func (f fakeProfiles) ResearcherURLs(_ context.Context, id string) ([]orcid.Link, error) {
	return f[id], nil
}

type fakePages map[string]string

func (f fakePages) Fetch(_ context.Context, u string) (homepage.Page, error) {
	h, ok := f[u]
	if !ok {
		return homepage.Page{}, errors.New("404")
	}
	return homepage.Page{URL: u, HTML: h}, nil
}

func newMatcher(t *testing.T) (*Service, *dbtest.Fake, *fakeScholar, *llm.FakeEmbedder) {
	t.Helper()
	year := time.Now().Year()
	sch := &fakeScholar{
		authors: []openalex.Author{
			{ID: "A1", Name: "Ada Fit", ORCID: "0000-0001-0000-0001", WorksCount: 120, HIndex: 30, LastActive: year, Institutions: []openalex.Institution{{ID: "I1", Name: "TU Example", CountryCode: "DE"}},
				Topics: []openalex.Topic{{ID: "T-nlp", Name: "nlp"}}},
			{ID: "A2", Name: "Low H", HIndex: 3, LastActive: year, Institutions: []openalex.Institution{{Name: "U", CountryCode: "DE"}}},
			{ID: "A3", Name: "Wrong Country", HIndex: 30, LastActive: year, Institutions: []openalex.Institution{{Name: "MIT", CountryCode: "US"}}},
			{ID: "A4", Name: "Inactive", HIndex: 30, LastActive: year - 4, Institutions: []openalex.Institution{{Name: "U", CountryCode: "DE"}}},
			{ID: "A5", Name: "Bo Other", ORCID: "0000-0001-0000-0005", HIndex: 12, LastActive: year - 1, Institutions: []openalex.Institution{{Name: "U Two", CountryCode: "DE"}},
				Topics: []openalex.Topic{{ID: "T-x", Name: "plant biology"}}},
			{ID: "A6", Name: "No Contact", HIndex: 20, LastActive: year, Institutions: []openalex.Institution{{Name: "U", CountryCode: "DE"}}}, // no ORCID, no homepage
		},
		works: []openalex.Work{
			{ID: "W1", DOI: "10.1/a", Title: "Bangla tokenizers at scale", Year: year, Abstract: "Tokenizers for Bangla.", Authors: []string{"A1"}},
			{ID: "W2", Title: "Leaf growth", Year: year, Authors: []string{"A5"}},
			{ID: "W-me", Title: "My ORCID paper", Year: year - 1, Authors: []string{"A-me"}},
			{ID: "W6", Title: "Unreachable but active", Year: year, Authors: []string{"A6"}},
		},
	}
	emb := &llm.FakeEmbedder{}
	fake := dbtest.New()
	profiles := fakeProfiles{
		"0000-0001-0000-0001": { // the researcher's own links: lab page, LinkedIn, Scholar (not a contact)
			{Name: "Lab", URL: "https://www.tu-example.de/~ada"},
			{Name: "LinkedIn", URL: "https://www.linkedin.com/in/ada"},
			{Name: "Scholar", URL: "https://scholar.google.com/citations?user=x"},
		},
		"0000-0001-0000-0005": {{Name: "Blog", URL: "bo.example.org"}},
	}
	pages := fakePages{
		"https://www.tu-example.de/~ada": `<p>Office: info@tu-example.de</p><a href="mailto:ada.fit@cs.tu-example.de">mail</a>`,
		"https://bo.example.org":         `<p>bo@example.org</p>`, // not his university's site: no email
	}
	svc := New(fake).WithMatching(sch, llm.NewEmbedder(nil, emb), nil).WithContacts(profiles, pages)
	return svc, fake, sch, emb
}

func onboard(t *testing.T, svc *Service, user string) {
	t.Helper()
	in := validInput()
	in.Interests = []string{"nlp", "tokenizers", "bangla"}
	in.Papers = "has"
	in.PaperLinks = []string{"10.1145/1.2", "https://orcid.org/0000-0002-1825-0097", "https://scholar.google.com/citations?user=x", "10.1000/missing"}
	_, err := svc.UpdateProfile(context.Background(), Call{UserID: user, Actor: ActorUser}, in)
	require.NoError(t, err)
}

func TestFindProfessorsGuards(t *testing.T) {
	ctx := context.Background()
	_, err := New(dbtest.New()).FindProfessors(ctx, Call{UserID: "u1"})
	require.ErrorIs(t, err, ErrMatchingDisabled)

	svc, _, _, _ := newMatcher(t)
	_, err = svc.FindProfessors(ctx, Call{UserID: "u1"})
	require.ErrorIs(t, err, ErrNotFound, "needs a profile")

	list, err := svc.ListProfessors(ctx, Call{UserID: "u1"}, ListInput{})
	require.ErrorIs(t, err, ErrNotFound)
	assert.Empty(t, list.Items)
}

func TestFindAndListProfessors(t *testing.T) {
	ctx := context.Background()
	svc, fake, sch, emb := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	onboard(t, svc, "u1")

	before, err := svc.ListProfessors(ctx, call, ListInput{})
	require.NoError(t, err)
	assert.True(t, before.NeedsRefresh, "never searched yet")

	res, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, FindResult{Candidates: 3, Updated: 3, Papers: 2, SkippedLinks: 2, Emails: 1}, res, "Scholar link + failed DOI skipped; A2/A3/A4 filtered")
	assert.Equal(t, []string{"DE"}, sch.authorQuery.Countries)
	assert.Equal(t, []string{"T-nlp", "T-shared", "T-tokenizers", "T-bangla"}, sch.authorQuery.TopicIDs, "deduplicated topics")
	assert.Len(t, fake.Papers["u1"], 2)
	assert.Equal(t, "find_professors", fake.Activity[len(fake.Activity)-1].Action)

	list, err := svc.ListProfessors(ctx, call, ListInput{})
	require.NoError(t, err)
	require.Len(t, list.Items, 2)
	top := list.Items[0]
	assert.Equal(t, "A1", top.OpenalexID, "the tokenizer researcher ranks above plant biology")
	assert.Greater(t, top.Match, list.Items[1].Match)
	assert.Equal(t, "TU Example", top.Institution)
	assert.Equal(t, []Topic{{ID: "T-nlp", Name: "nlp"}}, top.Topics)
	assert.Equal(t, []Paper{{Title: "Bangla tokenizers at scale", Year: time.Now().Year(), URL: "https://doi.org/10.1/a"}}, top.Papers)
	assert.Equal(t, "https://openalex.org/A1", top.SourceURL)
	assert.Equal(t, "ada.fit@cs.tu-example.de", *top.Email, "from her page on the university's domain; info@ skipped")
	assert.Equal(t, "https://www.tu-example.de/~ada", *top.EmailSourceURL)
	src := "https://orcid.org/0000-0001-0000-0001"
	assert.Equal(t, []Link{{"website", "https://www.tu-example.de/~ada", src}, {"linkedin", "https://www.linkedin.com/in/ada", src}}, top.Links, "Scholar dropped")
	bo := list.Items[1]
	assert.Nil(t, bo.Email, "a page off the university's domain never gives an email")
	assert.Equal(t, []Link{{"website", "https://bo.example.org", "https://orcid.org/0000-0001-0000-0005"}}, bo.Links)
	// A6 was found but has no way to be contacted, so it is not listed.

	// A second refresh within a week reuses everything: no new OpenAlex works calls, no new embeddings.
	worksCalls, embedCalls := sch.worksCalls, emb.Calls
	res, err = svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.Zero(t, res.Updated)
	assert.Equal(t, worksCalls+1, sch.worksCalls, "only the ORCID paper lookup")
	assert.Equal(t, embedCalls, emb.Calls)

	// The refresh itself is not undoable: undo skips it and reverses the profile update.
	undone, err := svc.UndoLast(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, "update_profile", undone.Action)
}

func TestListProfessorsFilters(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	onboard(t, svc, "u1")
	_, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)

	_, err = svc.ListProfessors(ctx, call, ListInput{Country: "Germany"})
	var verr *ValidationError
	require.ErrorAs(t, err, &verr)

	us, err := svc.ListProfessors(ctx, call, ListInput{Country: "us"})
	require.NoError(t, err)
	assert.Empty(t, us.Items, "nobody stored in the US")

	one, err := svc.ListProfessors(ctx, call, ListInput{Limit: 1})
	require.NoError(t, err)
	assert.Len(t, one.Items, 1)
}

func TestContactsForProfessorsSavedBefore(t *testing.T) {
	ctx := context.Background()
	svc, fake, sch, emb := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	onboard(t, svc, "u1")
	_, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)

	// A1 was saved before contact lookup existed: fresh papers, contacts never checked.
	delete(fake.Contacts, "A1")
	delete(fake.ContactsAt, "A1")
	worksCalls, embedCalls := sch.worksCalls, emb.Calls
	res, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Emails, "A1's contacts looked up again")
	assert.Equal(t, worksCalls+1, sch.worksCalls, "papers not refetched (only the user's ORCID lookup)")
	assert.Equal(t, embedCalls, emb.Calls)
	assert.Equal(t, "ada.fit@cs.tu-example.de", *fake.Contacts["A1"].Email)
}

func TestRecentPapersNotCrowdedOut(t *testing.T) {
	ctx := context.Background()
	svc, fake, sch, _ := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	onboard(t, svc, "u1")
	// A prolific co-author's 100 newest papers fill the batch's page before A1's paper.
	year := time.Now().Year()
	var prolific []openalex.Work
	for i := range worksPage {
		prolific = append(prolific, openalex.Work{ID: fmt.Sprintf("WP%d", i), Title: "Busy lab paper", Year: year, Authors: []string{"A5"}})
	}
	sch.works = append(prolific, sch.works...)

	_, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	var a1 []Paper
	require.NoError(t, json.Unmarshal(fake.Professors["A1"].LatestPapers, &a1))
	require.NotEmpty(t, a1, "A1 refetched on its own")
	assert.Equal(t, "Bangla tokenizers at scale", a1[0].Title)
	var a5 []Paper
	require.NoError(t, json.Unmarshal(fake.Professors["A5"].LatestPapers, &a5))
	assert.Len(t, a5, papersPerProf, "capped per professor")
}

func TestProfessorsWithoutPapersRetried(t *testing.T) {
	ctx := context.Background()
	svc, fake, sch, _ := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	onboard(t, svc, "u1")
	works := sch.works
	sch.works = nil // OpenAlex returned nothing the first time
	_, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.JSONEq(t, "[]", string(fake.Professors["A1"].LatestPapers))

	sch.works = works // fresh (< 7 days) but paperless: retried on the next refresh
	_, err = svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.Contains(t, string(fake.Professors["A1"].LatestPapers), "Bangla tokenizers")
}

func TestListOnlyOwnMatches(t *testing.T) {
	ctx := context.Background()
	svc, _, sch, _ := newMatcher(t)
	onboard(t, svc, "u1")
	_, err := svc.FindProfessors(ctx, Call{UserID: "u1", Actor: ActorUser})
	require.NoError(t, err)

	// u2's search finds nobody: u1's professors, though stored, must not appear for u2.
	onboard(t, svc, "u2")
	sch.authors = nil
	_, err = svc.FindProfessors(ctx, Call{UserID: "u2", Actor: ActorUser})
	require.NoError(t, err)
	list, err := svc.ListProfessors(ctx, Call{UserID: "u2"}, ListInput{})
	require.NoError(t, err)
	assert.Empty(t, list.Items)
}

func TestContactLinks(t *testing.T) {
	links := contactLinks([]orcid.Link{
		{URL: "http://www.example.org/ada/"}, // same as the homepage
		{URL: "javascript:alert(1)"},
		{URL: "https://linkedin.com/in/ada"},
		{URL: "https://linkedin.com/in/ada"},
		{URL: "https://a.example.com"}, {URL: "https://b.example.com"}, {URL: "https://c.example.com"},
	}, "https://example.org/ada", "src")
	assert.Equal(t, []Link{{"linkedin", "https://linkedin.com/in/ada", "src"}, {"website", "https://a.example.com", "src"},
		{"website", "https://b.example.com", "src"}}, links, "deduplicated, unsafe dropped, at most 3")
}

func TestFindProfessorsScholarError(t *testing.T) {
	svc, _, sch, _ := newMatcher(t)
	onboard(t, svc, "u1")
	sch.authorsErr = errors.New("openalex down")
	_, err := svc.FindProfessors(context.Background(), Call{UserID: "u1", Actor: ActorUser})
	require.ErrorContains(t, err, "openalex down")
}

func TestRateProfessorAndUndo(t *testing.T) {
	ctx := context.Background()
	svc, fake, _, _ := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	onboard(t, svc, "u1")
	_, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)

	var verr *ValidationError
	require.ErrorAs(t, svc.RateProfessor(ctx, call, "A1", VoteInput{Kind: "love"}), &verr)
	require.ErrorAs(t, svc.RateProfessor(ctx, call, "../etc", VoteInput{Kind: "up"}), &verr)
	require.ErrorIs(t, svc.RateProfessor(ctx, call, "A999", VoteInput{Kind: "up"}), ErrNotFound)

	require.NoError(t, svc.RateProfessor(ctx, call, "A1", VoteInput{Kind: "down"}))
	list, err := svc.ListProfessors(ctx, call, ListInput{})
	require.NoError(t, err)
	assert.Equal(t, "A5", list.Items[0].OpenalexID, "downvoted researcher sinks to the bottom")
	assert.Equal(t, "down", *list.Items[1].MyVote)

	logged := len(fake.Activity)
	require.NoError(t, svc.RateProfessor(ctx, call, "A1", VoteInput{Kind: "down"}))
	assert.Len(t, fake.Activity, logged, "same vote again is a no-op")

	require.NoError(t, svc.RateProfessor(ctx, call, "A1", VoteInput{Kind: "up"}))
	assert.Len(t, fake.Feedback, 1, "one vote per user and professor")

	// Another user doesn't see u1's vote.
	onboard(t, svc, "u2")
	_, err = svc.FindProfessors(ctx, Call{UserID: "u2", Actor: ActorUser})
	require.NoError(t, err)
	other, err := svc.ListProfessors(ctx, Call{UserID: "u2"}, ListInput{})
	require.NoError(t, err)
	for _, it := range other.Items {
		assert.Nil(t, it.MyVote)
	}

	// Undo up → back to down, then undo down → no vote.
	res, err := svc.UndoLast(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, "rate_professor", res.Action)
	assert.Equal(t, "down", fake.Feedback[0].Kind)
	_, err = svc.UndoLast(ctx, call)
	require.NoError(t, err)
	assert.Empty(t, fake.Feedback)
}

func faculty(name, country, orcid string, lastYear int32, counts string) db.CsrankingsFaculty {
	home := "https://example.org/" + name
	f := db.CsrankingsFaculty{Name: name, Affiliation: "CSR " + name, Country: country, Homepage: &home, LastYear: &lastYear, AreaCounts: []byte(counts)}
	if orcid != "" {
		f.Orcid = &orcid
	}
	var m map[string]float64
	_ = json.Unmarshal(f.AreaCounts, &m)
	for k := range m {
		f.Areas = append(f.Areas, k)
	}
	return f
}

func TestFindProfessorsCSRankings(t *testing.T) {
	ctx := context.Background()
	svc, fake, sch, _ := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	in := validInput()
	in.Areas = []string{"NLP", "nlp", "mlmining", "ai"}
	_, err := svc.UpdateProfile(ctx, call, in)
	require.NoError(t, err)

	year := int32(time.Now().Year())
	fake.Faculty = []db.CsrankingsFaculty{
		faculty("ada", "DE", "0000-0001-0000-0001", year, `{"nlp": 3.5}`),
		faculty("bo", "DE", "0000-0001-0000-0005", year-1, `{"mlmining": 9}`), // h-index not checked: CSRankings already curates
		faculty("ghost", "DE", "0000-0009-9999-9999", year, `{"nlp": 50}`),    // not on OpenAlex: dropped
		faculty("us", "US", "0000-0001-0000-0003", year, `{"nlp": 50}`),       // wrong country
		faculty("sec", "DE", "0000-0001-0000-0004", year, `{"sec": 50}`),      // other area
		faculty("old", "DE", "0000-0001-0000-0004", year-5, `{"nlp": 50}`),    // inactive
		faculty("noid", "DE", "", year, `{"nlp": 50}`),                        // no ORCID: never matched by name
	}
	// OpenAlex often splits one person into several profiles with the same ORCID: keep the main one.
	sch.authors = append(sch.authors, openalex.Author{ID: "A1frag", Name: "Ada", ORCID: "0000-0001-0000-0001", WorksCount: 1, HIndex: 1})

	res, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, 2, res.Candidates)
	assert.Equal(t, 1, sch.orcidCalls, "one OpenAlex request for all candidates")
	assert.Empty(t, sch.authorQuery.Countries, "topic search not used")

	list, err := svc.ListProfessors(ctx, call, ListInput{})
	require.NoError(t, err)
	require.Len(t, list.Items, 2)
	byID := map[string]ProfessorMatch{}
	for _, it := range list.Items {
		byID[it.OpenalexID] = it
	}
	ada := byID["A1"]
	assert.True(t, ada.CSRankings)
	assert.Equal(t, "https://example.org/ada", *ada.Homepage)
	assert.Equal(t, "CSR ada", ada.Institution, "CSRankings affiliation wins over OpenAlex")
	assert.Equal(t, "DE", ada.Country)
	assert.Nil(t, ada.Email, "CSRankings homepage example.org is not on her university's domain")
	assert.False(t, ada.StatsIncomplete)
	require.Contains(t, byID, "A5")
	assert.True(t, byID["A5"].StatsIncomplete, "OpenAlex lists 0 papers; CSRankings' adjusted 9 means 18+ top-venue papers")
}

func TestFindProfessorsCSRankingsFallback(t *testing.T) {
	ctx := context.Background()
	svc, _, sch, _ := newMatcher(t)
	call := Call{UserID: "u1", Actor: ActorUser}
	in := validInput()
	in.Areas = []string{"robotics", "vision", "graph"}
	_, err := svc.UpdateProfile(ctx, call, in)
	require.NoError(t, err)

	res, err := svc.FindProfessors(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, []string{"DE"}, sch.authorQuery.Countries, "no CSRankings match: topic search")
	assert.Equal(t, 3, res.Candidates)
}
