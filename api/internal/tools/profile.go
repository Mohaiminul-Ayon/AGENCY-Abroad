package tools

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

// ProfileInput is the full editable profile (PUT semantics: every field is replaced).
type ProfileInput struct {
	Language    string   `json:"language" validate:"required,oneof=en bn"`
	Countries   []string `json:"countries" validate:"max=20,dive,min=2,max=60"`
	Department  string   `json:"department" validate:"max=120"`
	DegreeMode  string   `json:"degree_mode" validate:"required,oneof=phd ms both"`
	Intake      string   `json:"intake" validate:"max=40"`
	Nationality string   `json:"nationality" validate:"required,max=60"`
	Cgpa        *float64 `json:"cgpa" validate:"omitnil,gte=0,lte=10"`
	CgpaScale   *float64 `json:"cgpa_scale" validate:"omitnil,gt=0,lte=10"`
	Ielts       *float64 `json:"ielts" validate:"omitnil,gte=0,lte=9"`
	Toefl       *int32   `json:"toefl" validate:"omitnil,gte=0,lte=120"`
	Gre         *int32   `json:"gre" validate:"omitnil,gte=260,lte=340"`
	Interests   []string `json:"interests" validate:"max=5,dive,min=1,max=60"`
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
	if err := s.check(in); err != nil {
		return db.Profile{}, err
	}
	if in.Cgpa != nil && in.CgpaScale != nil && *in.Cgpa > *in.CgpaScale {
		return db.Profile{}, &ValidationError{Msg: "cgpa cannot be greater than cgpa_scale"}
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
		if out, err = q.UpsertProfile(ctx, upsertParams(call.UserID, in)); err != nil {
			return fmt.Errorf("upsert profile: %w", err)
		}
		return logActivity(ctx, q, call, "update_profile", in, undo)
	})
	return out, err
}

func upsertParams(userID string, in ProfileInput) db.UpsertProfileParams {
	return db.UpsertProfileParams{
		UserID: userID, Language: in.Language, Countries: nonNil(in.Countries),
		Department: in.Department, DegreeMode: in.DegreeMode, Intake: in.Intake,
		Nationality: in.Nationality, Cgpa: in.Cgpa, CgpaScale: in.CgpaScale,
		Ielts: in.Ielts, Toefl: in.Toefl, Gre: in.Gre, Interests: nonNil(in.Interests),
	}
}

// nonNil keeps NOT NULL text[] columns from receiving NULL.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
