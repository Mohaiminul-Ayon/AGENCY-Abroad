// Package tools holds every user action. REST handlers (UI buttons) and the chat
// agent both call these methods, so the logic exists exactly once (AGENTS.md rule 10).
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

// Store is what tools need from the database: queries plus transactions.
type Store interface {
	db.Querier
	InTx(ctx context.Context, fn func(q db.Querier) error) error
}

// ErrNotFound means the requested row does not exist for this user.
var ErrNotFound = errors.New("not found")

// ValidationError is returned for bad input; handlers map it to HTTP 400.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

// Actor values for activity_log.actor.
const (
	ActorUser  = "user"
	ActorAgent = "agent"
)

// Call identifies who runs a tool. UserID always comes from the verified JWT.
type Call struct {
	UserID string
	Actor  string
}

// Service runs tools against a Store.
type Service struct {
	store    Store
	validate *validator.Validate

	// Professor matching (optional; see WithMatching).
	scholar Scholar
	embed   Embedder
	runs    JobRunner

	// Contact lookup (optional; see WithContacts).
	profiles Profiles
	pages    Pages
}

// New builds a Service.
func New(store Store) *Service {
	return &Service{store: store, validate: validator.New(validator.WithRequiredStructEnabled())}
}

func (s *Service) check(v any) error {
	if err := s.validate.Struct(v); err != nil {
		return &ValidationError{Msg: err.Error()}
	}
	return nil
}

// logActivity writes the activity_log row every action needs (AGENTS.md rule 11).
func logActivity(ctx context.Context, q db.Querier, call Call, action string, payload, undo any) error {
	p, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal %s payload: %w", action, err)
	}
	var u json.RawMessage
	if undo != nil {
		if u, err = json.Marshal(undo); err != nil {
			return fmt.Errorf("marshal %s undo payload: %w", action, err)
		}
	}
	if _, err := q.InsertActivity(ctx, db.InsertActivityParams{
		UserID: call.UserID, Actor: call.Actor, Action: action, Payload: p, UndoPayload: u,
	}); err != nil {
		return fmt.Errorf("log activity %s: %w", action, err)
	}
	return nil
}
