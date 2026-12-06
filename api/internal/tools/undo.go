package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

// UndoResult tells the caller which action was reversed.
type UndoResult struct {
	ActivityID int64  `json:"activity_id"`
	Action     string `json:"action"`
}

// UndoLast reverses the caller's most recent undoable action.
// Each new undoable tool adds its case to the switch below.
func (s *Service) UndoLast(ctx context.Context, call Call) (UndoResult, error) {
	var res UndoResult
	err := s.store.InTx(ctx, func(q db.Querier) error {
		a, err := q.LastUndoableActivity(ctx, call.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("load last activity: %w", err)
		}

		switch a.Action {
		case "update_profile":
			if err := undoProfile(ctx, q, call.UserID, a.UndoPayload); err != nil {
				return err
			}
		case "rate_professor":
			if err := undoVote(ctx, q, call.UserID, a.UndoPayload); err != nil {
				return err
			}
		case "set_mode":
			if err := undoMode(ctx, q, call.UserID, a.UndoPayload); err != nil {
				return err
			}
		default:
			return fmt.Errorf("undo: unsupported action %q", a.Action)
		}

		if err := q.MarkActivityUndone(ctx, db.MarkActivityUndoneParams{ID: a.ID, UserID: call.UserID}); err != nil {
			return fmt.Errorf("mark activity %d undone: %w", a.ID, err)
		}
		res = UndoResult{ActivityID: a.ID, Action: a.Action}
		return logActivity(ctx, q, call, "undo_last_action", res, nil)
	})
	return res, err
}

func undoProfile(ctx context.Context, q db.Querier, userID string, raw json.RawMessage) error {
	var u profileUndo
	if err := json.Unmarshal(raw, &u); err != nil {
		return fmt.Errorf("decode profile undo payload: %w", err)
	}
	if u.Previous == nil {
		if err := q.DeleteProfile(ctx, userID); err != nil {
			return fmt.Errorf("undo profile (delete): %w", err)
		}
		return nil
	}
	params := restoreParams(*u.Previous)
	params.UserID = userID // never trust a user id from a stored payload
	if _, err := q.UpsertProfile(ctx, params); err != nil {
		return fmt.Errorf("undo profile (restore): %w", err)
	}
	return nil
}
