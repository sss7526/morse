package stats

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
)

// answered returns answers to char: right of them right, then wrong of them
// wrong with mistaken in char's place.
func answered(char string, right, wrong int, mistaken string) []store.CharAnswer {
	return append(slices.Repeat([]store.CharAnswer{{Char: char, Correct: true}}, right),
		slices.Repeat([]store.CharAnswer{{Char: char, Mistaken: mistaken}}, wrong)...)
}

func labels(chars []Character) []string {
	var out []string
	for _, c := range chars {
		out = append(out, c.Label)
	}
	return out
}

func TestCharactersAreWeakestFirst(t *testing.T) {
	answers := slices.Concat(answered("K", 99, 1, ""), answered("M", 70, 30, ""), answered("U", 0, 1, ""),
		answered("AR", 0, 5, ""), answered("R", 8, 2, ""), answered("E", 8, 2, ""), answered("X", 1, 9, ""))

	got := Characters(answers, []string{"K", "M", "U", "E", "R", "S", "AR"})

	assert.Equal(t, []string{"AR", "U", "M", "E", "R", "K"}, labels(got), "equals in course order, S has no answer, X is no longer in the course")
}

func TestCharacterCoversTheRecentAnswers(t *testing.T) {
	answers := append(answered("B", 0, 40, "D"), answered("B", 90, 10, "6")...)
	for i := range answers {
		if answers[i].Correct {
			answers[i].Response = time.Duration(i) * time.Millisecond // 40 to 129.
		}
	}

	got := Characters(answers, []string{"B"})

	require.Len(t, got, 1)
	assert.Equal(t, Character{Label: "B", Answers: 100, Right: 90, Response: 84500 * time.Microsecond, Mistaken: []Mistake{{"6", 10}}}, got[0])
}

func TestCharacterChange(t *testing.T) {
	for name, tc := range map[string]struct {
		before, now, want int
	}{
		"2.4 errors":     {80, 92, 0},
		"2.6 errors":     {79, 92, 13},
		"worse":          {92, 79, -13},
		"nothing missed": {100, 100, 0},
		"all missed":     {0, 0, 0},
	} {
		answers := append(answered("B", tc.before, Recent-tc.before, ""), answered("B", tc.now, Recent-tc.now, "")...)
		older := append(answered("B", 0, 50, ""), answers...)

		assert.Equal(t, tc.want, Characters(answers, []string{"B"})[0].Change, name)
		assert.Equal(t, tc.want, Characters(older, []string{"B"})[0].Change, "%s, with older answers", name)
		assert.Zero(t, Characters(answers[1:], []string{"B"})[0].Change, "%s, one answer short", name)
	}
}

func TestCharacterMistakes(t *testing.T) {
	answers := slices.Concat(answered("B", 10, 1, "V"), answered("B", 0, 3, "D"), answered("B", 0, 5, ""), answered("B", 0, 3, "6"), answered("B", 0, 2, "#"))

	assert.Equal(t, []Mistake{{"6", 3}, {"D", 3}}, Characters(answers, []string{"B"})[0].Mistaken)
	assert.Empty(t, Characters(answered("B", 10, 1, "V"), []string{"B"})[0].Mistaken, "one mistake is no habit")
}

func TestResponseIsTheMedianOfTheRecentTimedAnswers(t *testing.T) {
	timed := func(n int, d time.Duration) []store.CharAnswer {
		a := store.CharAnswer{Char: "K"}
		a.Correct, a.Response = true, d
		return slices.Repeat([]store.CharAnswer{a}, n)
	}
	answers := slices.Concat(timed(200, 5*time.Second), timed(49, 2*time.Second), answered("K", 0, 30, "M"), timed(51, time.Second))

	assert.Equal(t, time.Second, Response(answers))
	assert.Zero(t, Response(answered("K", 3, 2, "M")), "no answer has a time")
}
