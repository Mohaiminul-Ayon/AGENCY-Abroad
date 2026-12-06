// Package dbtest provides an in-memory fake of the database for unit tests.
package dbtest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/match"
)

// Fake implements db.Querier (the parts tools use) plus InTx with rollback.
// Methods it does not override panic via the nil embedded interface, which flags
// a test that needs a new fake method.
type Fake struct {
	db.Querier
	mu          sync.Mutex
	Profiles    map[string]db.Profile
	Activity    []db.ActivityLog
	Professors  map[string]db.UpsertProfessorParams
	Verified    map[string]time.Time // professors.last_verified
	ProfileVecs map[string]db.UpsertProfileEmbeddingParams
	Papers      map[string][]db.InsertUserPaperParams
	Feedback    []db.InsertFeedbackParams
	Faculty     []db.CsrankingsFaculty // read-only in tests (cmd/profseed writes the real table)
	Contacts    map[string]db.SetProfessorContactsParams
	Matches     map[string][]string // user → professors their last search found
	ContactsAt  map[string]time.Time
}

// New returns an empty Fake.
func New() *Fake {
	return &Fake{
		Profiles: map[string]db.Profile{}, Professors: map[string]db.UpsertProfessorParams{},
		Verified: map[string]time.Time{}, ProfileVecs: map[string]db.UpsertProfileEmbeddingParams{},
		Papers: map[string][]db.InsertUserPaperParams{}, Contacts: map[string]db.SetProfessorContactsParams{},
		Matches: map[string][]string{}, ContactsAt: map[string]time.Time{},
	}
}

// InTx runs fn and restores the previous state if fn fails, like a rollback.
func (f *Fake) InTx(_ context.Context, fn func(q db.Querier) error) error {
	f.mu.Lock()
	profiles, activity, profs, verified := maps.Clone(f.Profiles), slices.Clone(f.Activity), maps.Clone(f.Professors), maps.Clone(f.Verified)
	vecs, papers, feedback := maps.Clone(f.ProfileVecs), maps.Clone(f.Papers), slices.Clone(f.Feedback)
	contacts, matches, contactsAt := maps.Clone(f.Contacts), maps.Clone(f.Matches), maps.Clone(f.ContactsAt)
	f.mu.Unlock()
	if err := fn(f); err != nil {
		f.mu.Lock()
		f.Profiles, f.Activity, f.Professors, f.Verified = profiles, activity, profs, verified
		f.ProfileVecs, f.Papers, f.Feedback = vecs, papers, feedback
		f.Contacts, f.Matches, f.ContactsAt = contacts, matches, contactsAt
		f.mu.Unlock()
		return err
	}
	return nil
}

func (f *Fake) GetProfile(_ context.Context, userID string) (db.Profile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.Profiles[userID]
	if !ok {
		return p, pgx.ErrNoRows
	}
	return p, nil
}

func (f *Fake) UpsertProfile(_ context.Context, a db.UpsertProfileParams) (db.Profile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := db.Profile{
		UserID: a.UserID, Language: a.Language, Countries: a.Countries, Department: a.Department,
		DegreeMode: a.DegreeMode, Intake: a.Intake, Nationality: a.Nationality, Cgpa: a.Cgpa,
		CgpaScale: a.CgpaScale, Ielts: a.Ielts, Toefl: a.Toefl, Gre: a.Gre,
		Interests: a.Interests, Papers: a.Papers, PaperLinks: a.PaperLinks, ActiveMode: a.ActiveMode, Areas: a.Areas,
		UpdatedAt: time.Now().UTC(),
	}
	f.Profiles[a.UserID] = p
	return p, nil
}

func (f *Fake) SetActiveMode(_ context.Context, a db.SetActiveModeParams) (db.Profile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.Profiles[a.UserID]
	if !ok {
		return p, pgx.ErrNoRows
	}
	p.ActiveMode, p.UpdatedAt = a.ActiveMode, time.Now().UTC()
	f.Profiles[a.UserID] = p
	return p, nil
}

func (f *Fake) DeleteProfile(_ context.Context, userID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Profiles, userID)
	return nil
}

func (f *Fake) InsertActivity(_ context.Context, a db.InsertActivityParams) (db.ActivityLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := db.ActivityLog{
		ID: int64(len(f.Activity) + 1), UserID: a.UserID, Actor: a.Actor, Action: a.Action,
		Payload: a.Payload, UndoPayload: a.UndoPayload, CreatedAt: time.Now().UTC(),
	}
	f.Activity = append(f.Activity, row)
	return row, nil
}

func (f *Fake) LastUndoableActivity(_ context.Context, userID string) (db.ActivityLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.Activity) - 1; i >= 0; i-- {
		a := f.Activity[i]
		if a.UserID == userID && a.UndoneAt == nil && a.UndoPayload != nil {
			return a, nil
		}
	}
	return db.ActivityLog{}, pgx.ErrNoRows
}

func (f *Fake) MarkActivityUndone(_ context.Context, a db.MarkActivityUndoneParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now().UTC()
	for i := range f.Activity {
		if f.Activity[i].ID == a.ID && f.Activity[i].UserID == a.UserID {
			f.Activity[i].UndoneAt = &now
		}
	}
	return nil
}

func (f *Fake) ProfessorHashes(_ context.Context, ids []string) ([]db.ProfessorHashesRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []db.ProfessorHashesRow
	for _, id := range ids {
		if p, ok := f.Professors[id]; ok {
			row := db.ProfessorHashesRow{OpenalexID: id, ContentHash: p.ContentHash, LastVerified: f.Verified[id],
				NoPapers: string(p.LatestPapers) == "[]"}
			if at, ok := f.ContactsAt[id]; ok {
				row.ContactsCheckedAt = &at
			}
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *Fake) UpsertProfessor(_ context.Context, a db.UpsertProfessorParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if old, ok := f.Professors[a.OpenalexID]; ok { // mirrors the SQL: keep CSRankings' homepage and flag
		if a.Homepage == nil {
			a.Homepage = old.Homepage
		}
		a.Csrankings = a.Csrankings || old.Csrankings
	}
	f.Professors[a.OpenalexID] = a
	f.Verified[a.OpenalexID] = time.Now()
	return nil
}

func (f *Fake) TouchProfessors(_ context.Context, ids []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range ids {
		if _, ok := f.Professors[id]; ok {
			f.Verified[id] = time.Now()
		}
	}
	return nil
}

func (f *Fake) ProfessorExists(_ context.Context, id string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.Professors[id]
	return ok, nil
}

func (f *Fake) SetProfessorContacts(_ context.Context, a db.SetProfessorContactsParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Contacts[a.OpenalexID] = a
	f.ContactsAt[a.OpenalexID] = time.Now()
	return nil
}

func (f *Fake) DeleteProfessorMatches(_ context.Context, userID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Matches, userID)
	return nil
}

func (f *Fake) InsertProfessorMatches(_ context.Context, a db.InsertProfessorMatchesParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range a.Ids {
		if _, ok := f.Professors[id]; !ok {
			return fmt.Errorf("professor_matches: %s violates the professors foreign key", id)
		}
		if !slices.Contains(f.Matches[a.UserID], id) {
			f.Matches[a.UserID] = append(f.Matches[a.UserID], id)
		}
	}
	return nil
}

// ListProfessorMatches mirrors the SQL: the user's own matches with a contact route, cosine
// similarity, country filter, downvotes last, CSRankings' top-venue count by ORCID.
func (f *Fake) ListProfessorMatches(_ context.Context, a db.ListProfessorMatchesParams) ([]db.ListProfessorMatchesRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	pe, ok := f.ProfileVecs[a.UserID]
	if !ok {
		return nil, nil
	}
	var rows []db.ListProfessorMatchesRow
	for _, id := range f.Matches[a.UserID] {
		p := f.Professors[id]
		c := f.Contacts[id]
		if len(c.Links) == 0 {
			c.Links = json.RawMessage("[]")
		}
		if p.Embedding == nil || !slices.Contains(a.Countries, p.Country) ||
			(c.Email == nil && p.Homepage == nil && string(c.Links) == "[]") {
			continue
		}
		var vote *string
		for _, fb := range f.Feedback {
			if fb.UserID == a.UserID && fb.TargetType == "match" && fb.TargetID == id && (fb.Kind == "up" || fb.Kind == "down") {
				k := fb.Kind
				vote = &k
			}
		}
		rows = append(rows, db.ListProfessorMatchesRow{
			OpenalexID: id, Orcid: p.Orcid, Name: p.Name, Institution: p.Institution, Country: p.Country,
			WorksCount: p.WorksCount, CitedByCount: p.CitedByCount, HIndex: p.HIndex, LastActiveYear: p.LastActiveYear,
			Topics: p.Topics, LatestPapers: p.LatestPapers, SourceUrl: p.SourceUrl, LastVerified: f.Verified[id],
			Homepage: p.Homepage, Csrankings: p.Csrankings,
			Email: c.Email, EmailSourceUrl: c.EmailSourceUrl, Links: c.Links, TopVenuePapers: f.topVenue(p.Orcid),
			Score: match.Cosine(pe.Embedding.Slice(), p.Embedding.Slice()), MyVote: vote,
		})
	}
	down := func(r db.ListProfessorMatchesRow) bool { return r.MyVote != nil && *r.MyVote == "down" }
	sort.Slice(rows, func(i, j int) bool {
		if down(rows[i]) != down(rows[j]) {
			return !down(rows[i])
		}
		return rows[i].Score > rows[j].Score
	})
	if len(rows) > int(a.Lim) {
		rows = rows[:a.Lim]
	}
	return rows, nil
}

func (f *Fake) topVenue(orcid *string) float64 {
	best := 0.0
	for _, fc := range f.Faculty {
		if orcid == nil || fc.Orcid == nil || *fc.Orcid != *orcid {
			continue
		}
		var counts map[string]float64
		_ = json.Unmarshal(fc.AreaCounts, &counts)
		sum := 0.0
		for _, v := range counts {
			sum += v
		}
		best = max(best, sum)
	}
	return best
}

func (f *Fake) GetProfileEmbeddingHash(_ context.Context, userID string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	pe, ok := f.ProfileVecs[userID]
	if !ok {
		return "", pgx.ErrNoRows
	}
	return pe.InputHash, nil
}

func (f *Fake) UpsertProfileEmbedding(_ context.Context, a db.UpsertProfileEmbeddingParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ProfileVecs[a.UserID] = a
	return nil
}

func (f *Fake) DeleteUserPapers(_ context.Context, userID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Papers, userID)
	return nil
}

func (f *Fake) InsertUserPaper(_ context.Context, a db.InsertUserPaperParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Papers[a.UserID] = append(f.Papers[a.UserID], a)
	return nil
}

func (f *Fake) GetVote(_ context.Context, a db.GetVoteParams) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, fb := range f.Feedback {
		if fb.UserID == a.UserID && fb.TargetType == a.TargetType && fb.TargetID == a.TargetID && (fb.Kind == "up" || fb.Kind == "down") {
			return fb.Kind, nil
		}
	}
	return "", pgx.ErrNoRows
}

func (f *Fake) DeleteVote(_ context.Context, a db.DeleteVoteParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Feedback = slices.DeleteFunc(f.Feedback, func(fb db.InsertFeedbackParams) bool {
		return fb.UserID == a.UserID && fb.TargetType == a.TargetType && fb.TargetID == a.TargetID && (fb.Kind == "up" || fb.Kind == "down")
	})
	return nil
}

func (f *Fake) InsertFeedback(_ context.Context, a db.InsertFeedbackParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Feedback = append(f.Feedback, a)
	return nil
}

func (f *Fake) CSRankingsCandidates(_ context.Context, a db.CSRankingsCandidatesParams) ([]db.CSRankingsCandidatesRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var rows []db.CSRankingsCandidatesRow
	for _, fc := range f.Faculty {
		overlap := slices.ContainsFunc(fc.Areas, func(x string) bool { return slices.Contains(a.Areas, x) })
		if !slices.Contains(a.Countries, fc.Country) || !overlap || fc.Orcid == nil || fc.LastYear == nil || *fc.LastYear < a.SinceYear {
			continue
		}
		var counts map[string]float64
		if err := json.Unmarshal(fc.AreaCounts, &counts); err != nil {
			return nil, err
		}
		score := 0.0
		for _, ar := range a.Areas {
			score += counts[ar]
		}
		rows = append(rows, db.CSRankingsCandidatesRow{
			Name: fc.Name, Affiliation: fc.Affiliation, Country: fc.Country, Homepage: fc.Homepage, Orcid: *fc.Orcid, AreaScore: score,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].AreaScore != rows[j].AreaScore {
			return rows[i].AreaScore > rows[j].AreaScore
		}
		return rows[i].Name < rows[j].Name
	})
	if len(rows) > int(a.Lim) {
		rows = rows[:a.Lim]
	}
	return rows, nil
}
