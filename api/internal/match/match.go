// Package match builds the texts that get embedded for professor matching and compares vectors.
// Match score = cosine similarity of embeddings (PRD §9): no LLM text generation involved.
package match

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strings"
)

// Paper is the part of a paper that feeds an embedding.
type Paper struct {
	Title    string
	Abstract string
}

const (
	maxAbstract = 600  // chars per abstract: titles + openings carry most of the topic signal
	maxText     = 8000 // keeps one embedding input well under model limits
)

// ProfileText describes what the student wants to research. Names, scores and nationality are
// left out on purpose: they say nothing about research fit and shouldn't leave the app.
func ProfileText(department string, interests []string, papers []Paper) string {
	var b strings.Builder
	b.WriteString("Field: " + department + ".")
	if len(interests) > 0 {
		b.WriteString(" Research interests: " + strings.Join(interests, ", ") + ".")
	}
	writePapers(&b, "My papers", papers)
	return capText(b.String())
}

// ProfessorText describes a researcher by topics and recent work only (no name or institution,
// so prestige doesn't leak into the similarity).
func ProfessorText(topics []string, papers []Paper) string {
	var b strings.Builder
	if len(topics) > 0 {
		b.WriteString("Research topics: " + strings.Join(topics, ", ") + ".")
	}
	writePapers(&b, "Recent papers", papers)
	return capText(strings.TrimSpace(b.String()))
}

func writePapers(b *strings.Builder, label string, papers []Paper) {
	if len(papers) == 0 {
		return
	}
	b.WriteString(" " + label + ":")
	for _, p := range papers {
		b.WriteString(" " + strings.TrimSuffix(p.Title, ".") + ".")
		if a := []rune(p.Abstract); len(a) > 0 {
			b.WriteString(" " + string(a[:min(len(a), maxAbstract)]))
		}
	}
}

func capText(s string) string {
	if r := []rune(s); len(r) > maxText {
		return string(r[:maxText])
	}
	return s
}

// Hash identifies an embedding input; equal hash → reuse the stored vector.
func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Cosine similarity in [-1, 1]; 0 for empty or zero vectors. Postgres computes the same with
// 1 - (a <=> b); this copy serves tests and the in-memory fake.
func Cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// Percent turns a similarity into the 0–100 number shown in the UI.
func Percent(sim float64) int {
	return int(math.Round(math.Max(0, math.Min(1, sim)) * 100))
}
