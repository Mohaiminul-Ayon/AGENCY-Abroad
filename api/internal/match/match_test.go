package match

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProfileText(t *testing.T) {
	got := ProfileText("CSE", []string{"NLP", "vision"}, []Paper{{Title: "Tokenizers.", Abstract: "We study tokenizers."}})
	assert.Equal(t, "Field: CSE. Research interests: NLP, vision. My papers: Tokenizers. We study tokenizers.", got)
	assert.Equal(t, "Field: CSE.", ProfileText("CSE", nil, nil))
}

func TestProfessorTextCapsLength(t *testing.T) {
	long := strings.Repeat("x", 5000)
	got := ProfessorText([]string{"NLP"}, []Paper{{Title: "A", Abstract: long}, {Title: "B", Abstract: long}})
	assert.Contains(t, got, "Research topics: NLP. Recent papers: A. ")
	assert.Less(t, len(got), 1400, "each abstract is cut to 600 chars")
	assert.Equal(t, "", ProfessorText(nil, nil))
	huge := make([]Paper, 40)
	for i := range huge {
		huge[i] = Paper{Title: strings.Repeat("t", 300), Abstract: long}
	}
	assert.Len(t, []rune(ProfessorText(nil, huge)), maxText)
}

func TestCosineAndPercent(t *testing.T) {
	assert.InDelta(t, 1, Cosine([]float32{1, 2}, []float32{2, 4}), 1e-9)
	assert.InDelta(t, 0, Cosine([]float32{1, 0}, []float32{0, 1}), 1e-9)
	assert.Zero(t, Cosine([]float32{0, 0}, []float32{1, 1}))
	assert.Zero(t, Cosine([]float32{1}, []float32{1, 2}))
	assert.Equal(t, 73, Percent(0.7349))
	assert.Equal(t, 0, Percent(-0.2))
	assert.Equal(t, 100, Percent(1.3))
	assert.Equal(t, Hash("a"), Hash("a"))
	assert.NotEqual(t, Hash("a"), Hash("b"))
}
