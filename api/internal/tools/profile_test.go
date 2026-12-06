package tools

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/db/dbtest"
)

func ptr[T any](v T) *T { return &v }

var nextIntake = fmt.Sprintf("fall %d", time.Now().Year()+1)

func validInput() ProfileInput {
	return ProfileInput{
		Language: "en", Countries: []string{"DE"}, Department: "CSE",
		DegreeMode: "phd", Intake: nextIntake, Nationality: "Bangladesh",
		Cgpa: ptr(3.6), CgpaScale: ptr(4.0), Ielts: ptr(7.0), Papers: "unknown",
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
		{"too few interests", func(p *ProfileInput) { p.Interests = []string{"nlp", "vision"} }},
		{"unknown area", func(p *ProfileInput) { p.Areas = []string{"nlp", "cooking"} }},
		{"too many areas", func(p *ProfileInput) { p.Areas = []string{"ai", "nlp", "vision", "sec", "mod", "hpc"} }},
		{"areas and interests over 5 together", func(p *ProfileInput) {
			p.Interests = []string{"a", "b", "c"}
			p.Areas = []string{"nlp", "vision", "sec"}
		}},
		{"areas and interests under 3 together", func(p *ProfileInput) { p.Interests = []string{"a"}; p.Areas = []string{"nlp"} }},
		{"duplicate interests count once", func(p *ProfileInput) { p.Interests = []string{"NLP", "nlp ", "vision"} }},
		{"no countries", func(p *ProfileInput) { p.Countries = nil }},
		{"country not an ISO code", func(p *ProfileInput) { p.Countries = []string{"Germany"} }},
		{"no department", func(p *ProfileInput) { p.Department = "  " }},
		{"intake free text", func(p *ProfileInput) { p.Intake = "next year" }},
		{"intake in the past", func(p *ProfileInput) { p.Intake = "fall 2020" }},
		{"intake too far ahead", func(p *ProfileInput) { p.Intake = fmt.Sprintf("fall %d", time.Now().Year()+5) }},
		{"cgpa without scale", func(p *ProfileInput) { p.CgpaScale = nil }},
		{"bad papers value", func(p *ProfileInput) { p.Papers = "maybe" }},
		{"has papers but no links", func(p *ProfileInput) { p.Papers = "has" }},
		{"links without has", func(p *ProfileInput) { p.PaperLinks = []string{"10.1000/xyz"} }},
		{"link not a paper source", func(p *ProfileInput) {
			p.Papers, p.PaperLinks = "has", []string{"https://evil.example/paper"}
		}},
		{"javascript link", func(p *ProfileInput) { p.Papers, p.PaperLinks = "has", []string{"javascript:alert(1)"} }},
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

func TestUpdateProfileNormalizes(t *testing.T) {
	fake := dbtest.New()
	in := validInput()
	in.Countries = []string{" de", "DE", "us"}
	in.Department = "  Computer Science "
	in.Intake = "  Fall   " + nextIntake[5:]
	in.Interests = []string{"NLP", " nlp", "Vision", "Robotics"}
	in.Areas = []string{"NLP", " nlp", "robotics"}
	in.Papers = "has"
	in.PaperLinks = []string{
		"10.1145/3292500.3330701",
		"https://doi.org/10.1145/3292500.3330701",
		"https://orcid.org/0000-0002-1825-0097",
		"0000-0002-1825-009X",
		"https://scholar.google.com/citations?user=abc",
		" 10.1145/3292500.3330701 ",
	}
	p, err := New(fake).UpdateProfile(context.Background(), Call{UserID: "u1", Actor: ActorUser}, in)
	require.NoError(t, err)
	assert.Equal(t, []string{"DE", "US"}, p.Countries)
	assert.Equal(t, "Computer Science", p.Department)
	assert.Equal(t, nextIntake, p.Intake)
	assert.Equal(t, []string{"NLP", "Vision", "Robotics"}, p.Interests)
	assert.Equal(t, []string{"nlp", "robotics"}, p.Areas)
	assert.Len(t, p.PaperLinks, 5, "the duplicate DOI is dropped")
	assert.Equal(t, "phd", p.ActiveMode, "active mode follows degree_mode")
}

func TestSetMode(t *testing.T) {
	ctx := context.Background()
	fake := dbtest.New()
	svc := New(fake)
	call := Call{UserID: "u1", Actor: ActorUser}

	_, err := svc.SetMode(ctx, call, ModeInput{Mode: "ms"})
	require.ErrorIs(t, err, ErrNotFound, "no profile yet")

	_, err = svc.UpdateProfile(ctx, call, validInput()) // degree_mode phd
	require.NoError(t, err)
	_, err = svc.SetMode(ctx, call, ModeInput{Mode: "ms"})
	var verr *ValidationError
	require.ErrorAs(t, err, &verr, "toggle needs degree_mode both")

	in := validInput()
	in.DegreeMode = "both"
	p, err := svc.UpdateProfile(ctx, call, in)
	require.NoError(t, err)
	assert.Equal(t, "phd", p.ActiveMode, "both starts on phd")

	_, err = svc.SetMode(ctx, call, ModeInput{Mode: "mba"})
	require.ErrorAs(t, err, &verr)

	p, err = svc.SetMode(ctx, call, ModeInput{Mode: "ms"})
	require.NoError(t, err)
	assert.Equal(t, "ms", p.ActiveMode)
	logged := len(fake.Activity)

	_, err = svc.SetMode(ctx, call, ModeInput{Mode: "ms"})
	require.NoError(t, err)
	assert.Len(t, fake.Activity, logged, "no-op switch is not logged")

	// Editing the profile keeps the chosen mode while degree_mode stays both.
	p, err = svc.UpdateProfile(ctx, call, in)
	require.NoError(t, err)
	assert.Equal(t, "ms", p.ActiveMode)

	// Undo the profile edit, then the mode switch.
	_, err = svc.UndoLast(ctx, call)
	require.NoError(t, err)
	res, err := svc.UndoLast(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, "set_mode", res.Action)
	p, err = svc.GetProfile(ctx, call)
	require.NoError(t, err)
	assert.Equal(t, "phd", p.ActiveMode)

	// Another user can't undo u1's switch.
	_, err = svc.UndoLast(ctx, Call{UserID: "u2", Actor: ActorUser})
	require.ErrorIs(t, err, ErrNotFound)
}
