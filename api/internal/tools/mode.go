package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

// ModeInput switches the PhD/Masters toggle (PRD F3).
type ModeInput struct {
	Mode string `json:"mode" validate:"required,oneof=phd ms"`
}

type modeUndo struct {
	Previous string `json:"previous"`
}

// SetMode changes the active mode. Only users who chose degree_mode "both" have a toggle.
// Setting the mode that is already active changes nothing and logs nothing.
func (s *Service) SetMode(ctx context.Context, call Call, in ModeInput) (db.Profile, error) {
	if err := s.check(in); err != nil {
		return db.Profile{}, err
	}
	var out db.Profile
	err := s.store.InTx(ctx, func(q db.Querier) error {
		prev, err := q.GetProfile(ctx, call.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("load profile: %w", err)
		}
		if prev.DegreeMode != "both" {
			return &ValidationError{Msg: `the PhD/Masters toggle needs degree_mode "both"`}
		}
		if prev.ActiveMode == in.Mode {
			out = prev
			return nil
		}
		if out, err = q.SetActiveMode(ctx, db.SetActiveModeParams{UserID: call.UserID, ActiveMode: in.Mode}); err != nil {
			return fmt.Errorf("set active mode: %w", err)
		}
		return logActivity(ctx, q, call, "set_mode", in, modeUndo{Previous: prev.ActiveMode})
	})
	return out, err
}

func undoMode(ctx context.Context, q db.Querier, userID string, raw json.RawMessage) error {
	var u modeUndo
	if err := json.Unmarshal(raw, &u); err != nil {
		return fmt.Errorf("decode mode undo payload: %w", err)
	}
	if _, err := q.SetActiveMode(ctx, db.SetActiveModeParams{UserID: userID, ActiveMode: u.Previous}); err != nil {
		return fmt.Errorf("undo set_mode: %w", err)
	}
	return nil
}
