package tools

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db/dbtest"
)

func ptr[T any](v T) *T { return &v }

func validInput() ProfileInput {
	return ProfileInput{
		Language: "en", Countries: []string{"Germany"}, Department: "CSE",
		DegreeMode: "phd", Intake: "Fall 2027", Nationality: "Bangladesh",
		Cgpa: ptr(3.6), CgpaScale: ptr(4.0), Ielts: ptr(7.0),
	}
}

func TestUpdateProfileValidation(t *testing.T) {
	cases := []struct {
		name string
		edit func(*ProfileInput)
	}{
		{"bad language", func(p *ProfileInput) { p.Language = "fr" }},
		{"bad mode", func(p *ProfileInput) { p.DegreeMode = "mba" }},
		{"ielts over 9", func(p *ProfileInput) { p.Ielts = ptr(9.5) }},
		{"gre too low", func(p *ProfileInput) { p.Gre = ptr(int32(100)) }},
		{"cgpa above scale", func(p *ProfileInput) { p.Cgpa = ptr(4.5) }},
		{"too many interests", func(p *ProfileInput) { p.Interests = []string{"a", "b", "c", "d", "e", "f"} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := dbtest.New()
			in := validInput()
			tc.edit(&in)
			_, err := New(fake).UpdateProfile(context.Background(), Call{UserID: "u1", Actor: ActorUser}, in)
			var verr *ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Empty(t, fake.Profiles, "nothing written on validation error")
			assert.Empty(t, fake.Activity)
		})
	}
}

func TestUpdateProfileAndUndo(t *testing.T) {
	ctx := context.Background()
	fake := dbtest.New()
	svc := New(fake)
	call := Call{UserID: "u1", Actor: ActorAgent}

	_, err := svc.GetProfile(ctx, call)
	require.ErrorIs(t, err, ErrNotFound)

	// First update creates the profile; second changes it.
	_, err = svc.UpdateProfile(ctx, call, validInput())
	require.NoError(t, err)
	in := validInput()
	in.Ielts = ptr(7.5)
	p, err := svc.UpdateProfile(ctx, call, in)
	require.NoError(t, err)
	assert.Equal(t, 7.5, *p.Ielts)
	assert.Equal(t, []string{}, p.Interests, "nil slices stored as empty")
	require.Len(t, fake.Activity, 2)
	assert.Equal(t, "agent", fake.Activity[1].Actor)

	// Undo #1 restores IELTS 7.0.
	res, err := svc.UndoLast(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, "update_profile", res.Action)
	p, err = svc.GetProfile(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, 7.0, *p.Ielts)

	// Undo #2 removes the profile entirely (there was none before).
	_, err = svc.UndoLast(ctx, call)
	require.NoError(t, err)
	_, err = svc.GetProfile(ctx, call)
	require.ErrorIs(t, err, ErrNotFound)

	// Undo log rows are not themselves undoable.
	_, err = svc.UndoLast(ctx, call)
	require.ErrorIs(t, err, ErrNotFound)

	// Other users never see u1's history.
	_, err = svc.UndoLast(ctx, Call{UserID: "u2", Actor: ActorUser})
	require.ErrorIs(t, err, ErrNotFound)
}
