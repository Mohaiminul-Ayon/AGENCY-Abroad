package tools

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/csrankings"
)

// ProfileInput is the full editable profile (PUT semantics: every field is replaced).
// normalize runs before validation, so stored values are trimmed, deduplicated and canonical.
type ProfileInput struct {
	Language    string   `json:"language" validate:"required,oneof=en bn"`
	Countries   []string `json:"countries" validate:"min=1,max=20,dive,iso3166_1_alpha2"` // ISO codes, e.g. "DE"
	Department  string   `json:"department" validate:"required,max=120"`
	DegreeMode  string   `json:"degree_mode" validate:"required,oneof=phd ms both"`
	Intake      string   `json:"intake" validate:"required"` // "fall 2027"; format checked in checkProfile
	Nationality string   `json:"nationality" validate:"required,max=60"`
	Cgpa        *float64 `json:"cgpa" validate:"omitnil,gte=0,lte=10"`
	CgpaScale   *float64 `json:"cgpa_scale" validate:"omitnil,gt=0,lte=10"`
	Ielts       *float64 `json:"ielts" validate:"omitnil,gte=0,lte=9"`
	Toefl       *int32   `json:"toefl" validate:"omitnil,gte=0,lte=120"`
	Gre         *int32   `json:"gre" validate:"omitnil,gte=260,lte=340"`
	Interests   []string `json:"interests" validate:"max=5,dive,min=1,max=60"` // free text; with areas: 0 (skipped) or 3–5 in total
	Papers      string   `json:"papers" validate:"required,oneof=unknown none has"`
	PaperLinks  []string `json:"paper_links" validate:"max=10,dive,max=300"` // DOI, ORCID or Google Scholar
	Areas       []string `json:"areas" validate:"max=5"`                     // CS interests picked from the CSRankings areas (PRD F17.1)
}

var (
	intakeRe = regexp.MustCompile(`^(fall|spring|summer|winter) (\d{4})$`)
	doiRe    = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)
	orcidRe  = regexp.MustCompile(`^\d{4}-\d{4}-\d{4}-\d{3}[\dX]$`)
)

func (in *ProfileInput) normalize() {
	in.Department = strings.TrimSpace(in.Department)
	in.Nationality = strings.TrimSpace(in.Nationality)
	in.Intake = strings.ToLower(strings.Join(strings.Fields(in.Intake), " "))
	in.Countries = dedupe(in.Countries, strings.ToUpper)
	in.Interests = dedupe(in.Interests, func(s string) string { return s })
	in.PaperLinks = dedupe(in.PaperLinks, func(s string) string { return s })
	in.Areas = dedupe(in.Areas, strings.ToLower)
}

// dedupe trims, applies canon, drops empties and case-insensitive duplicates, keeping order.
func dedupe(list []string, canon func(string) string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range list {
		v = canon(strings.TrimSpace(v))
		if k := strings.ToLower(v); v != "" && !seen[k] {
			seen[k] = true
			out = append(out, v)
		}
	}
	return out
}

// checkProfile holds the cross-field rules the validate tags can't express.
func checkProfile(in ProfileInput, now time.Time) error {
	m := intakeRe.FindStringSubmatch(in.Intake)
	if m == nil {
		return &ValidationError{Msg: `intake must look like "fall 2027" (fall, spring, summer or winter + year)`}
	}
	if y, _ := strconv.Atoi(m[2]); y < now.Year() || y > now.Year()+4 {
		return &ValidationError{Msg: fmt.Sprintf("intake year must be between %d and %d", now.Year(), now.Year()+4)}
	}
	if (in.Cgpa == nil) != (in.CgpaScale == nil) {
		return &ValidationError{Msg: "cgpa and cgpa_scale must be given together"}
	}
	if in.Cgpa != nil && *in.Cgpa > *in.CgpaScale {
		return &ValidationError{Msg: "cgpa cannot be greater than cgpa_scale"}
	}
	// CS users pick suggested areas and/or type their own; both count as interests.
	if n := len(in.Interests) + len(in.Areas); n != 0 && (n < 3 || n > 5) {
		return &ValidationError{Msg: "give 3 to 5 research interests, or skip them"}
	}
	switch {
	case in.Papers == "has" && len(in.PaperLinks) == 0:
		return &ValidationError{Msg: "add at least one paper link (DOI, ORCID or Google Scholar)"}
	case in.Papers != "has" && len(in.PaperLinks) > 0:
		return &ValidationError{Msg: `paper_links are only allowed when papers is "has"`}
	}
	for _, a := range in.Areas {
		if !csrankings.IsArea(a) {
			return &ValidationError{Msg: fmt.Sprintf("%q is not a known research area", a)}
		}
	}
	for _, l := range in.PaperLinks {
		if !validPaperLink(l) {
			return &ValidationError{Msg: fmt.Sprintf("%q is not a DOI, ORCID iD or Google Scholar link", l)}
		}
	}
	return nil
}

func validPaperLink(s string) bool {
	if doiRe.MatchString(s) || orcidRe.MatchString(s) {
		return true
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	switch host {
	case "doi.org", "dx.doi.org":
		return doiRe.MatchString(strings.TrimPrefix(u.Path, "/"))
	case "orcid.org":
		return orcidRe.MatchString(strings.TrimPrefix(u.Path, "/"))
	default:
		return strings.HasPrefix(host, "scholar.google.") && u.Path != ""
	}
}

// profileUndo restores the profile as it was; Previous == nil means "there was none".
type profileUndo struct {
	Previous *db.Profile `json:"previous"`
}

// GetProfile returns the caller's profile or ErrNotFound.
func (s *Service) GetProfile(ctx context.Context, call Call) (db.Profile, error) {
	p, err := s.store.GetProfile(ctx, call.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	if err != nil {
		return p, fmt.Errorf("get profile: %w", err)
	}
	return p, nil
}

// UpdateProfile replaces the caller's profile and logs an undoable activity.
func (s *Service) UpdateProfile(ctx context.Context, call Call, in ProfileInput) (db.Profile, error) {
	in.normalize()
	if err := s.check(in); err != nil {
		return db.Profile{}, err
	}
	if err := checkProfile(in, time.Now()); err != nil {
		return db.Profile{}, err
	}

	var out db.Profile
	err := s.store.InTx(ctx, func(q db.Querier) error {
		undo := profileUndo{}
		prev, err := q.GetProfile(ctx, call.UserID)
		switch {
		case err == nil:
			undo.Previous = &prev
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("load previous profile: %w", err)
		}
		if out, err = q.UpsertProfile(ctx, upsertParams(call.UserID, in, activeMode(in.DegreeMode, undo.Previous))); err != nil {
			return fmt.Errorf("upsert profile: %w", err)
		}
		return logActivity(ctx, q, call, "update_profile", in, undo)
	})
	return out, err
}

// activeMode keeps the PhD/Masters toggle consistent: it equals degree_mode unless that is
// "both", in which case the user's previous choice (or "phd") is kept.
func activeMode(degreeMode string, prev *db.Profile) string {
	if degreeMode != "both" {
		return degreeMode
	}
	if prev != nil && prev.ActiveMode != "" {
		return prev.ActiveMode
	}
	return "phd"
}

func upsertParams(userID string, in ProfileInput, mode string) db.UpsertProfileParams {
	return db.UpsertProfileParams{
		UserID: userID, Language: in.Language, Countries: nonNil(in.Countries),
		Department: in.Department, DegreeMode: in.DegreeMode, Intake: in.Intake,
		Nationality: in.Nationality, Cgpa: in.Cgpa, CgpaScale: in.CgpaScale,
		Ielts: in.Ielts, Toefl: in.Toefl, Gre: in.Gre, Interests: nonNil(in.Interests),
		Papers: in.Papers, PaperLinks: nonNil(in.PaperLinks), ActiveMode: mode, Areas: nonNil(in.Areas),
	}
}

// restoreParams turns a stored profile back into upsert params (used by undo).
func restoreParams(p db.Profile) db.UpsertProfileParams {
	return db.UpsertProfileParams{
		UserID: p.UserID, Language: p.Language, Countries: nonNil(p.Countries),
		Department: p.Department, DegreeMode: p.DegreeMode, Intake: p.Intake,
		Nationality: p.Nationality, Cgpa: p.Cgpa, CgpaScale: p.CgpaScale,
		Ielts: p.Ielts, Toefl: p.Toefl, Gre: p.Gre, Interests: nonNil(p.Interests),
		Papers: p.Papers, PaperLinks: nonNil(p.PaperLinks), ActiveMode: p.ActiveMode, Areas: nonNil(p.Areas),
	}
}

// nonNil keeps NOT NULL text[] columns from receiving NULL.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
