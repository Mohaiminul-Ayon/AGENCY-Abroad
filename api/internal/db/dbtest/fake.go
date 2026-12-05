// Package dbtest provides an in-memory fake of the database for unit tests.
package dbtest

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db"
)

// Fake implements db.Querier (the parts tools use) plus InTx with rollback.
// Methods it does not override panic via the nil embedded interface, which flags
// a test that needs a new fake method.
type Fake struct {
	db.Querier
	mu       sync.Mutex
	Profiles map[string]db.Profile
	Activity []db.ActivityLog
}

// New returns an empty Fake.
func New() *Fake { return &Fake{Profiles: map[string]db.Profile{}} }

// InTx runs fn and restores the previous state if fn fails, like a rollback.
func (f *Fake) InTx(_ context.Context, fn func(q db.Querier) error) error {
	f.mu.Lock()
	profiles, activity := maps.Clone(f.Profiles), slices.Clone(f.Activity)
	f.mu.Unlock()
	if err := fn(f); err != nil {
		f.mu.Lock()
		f.Profiles, f.Activity = profiles, activity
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
		Interests: a.Interests, Papers: a.Papers, PaperLinks: a.PaperLinks, ActiveMode: a.ActiveMode,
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
