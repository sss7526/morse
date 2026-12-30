package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/store"
)

// charAnswers returns right answers to char after wrong ones, in which
// mistaken stood in its place.
func charAnswers(char string, right, wrong int, mistaken string) []store.CharAnswer {
	ok := store.CharAnswer{Char: char}
	ok.Correct, ok.Response = true, 640*time.Millisecond
	return append(slices.Repeat([]store.CharAnswer{{Char: char, Mistaken: mistaken}}, wrong),
		slices.Repeat([]store.CharAnswer{ok}, right)...)
}

func TestCharacterList(t *testing.T) {
	answers := slices.Concat(charAnswers("K", 97, 3, "M"), charAnswers("B", 20, 80, ""), charAnswers("B", 77, 14, "6"), charAnswers("B", 0, 9, "D"),
		charAnswers("M", 0, 1, "K"), charAnswers("X", 5, 0, ""))

	l := newCharacterList(drill.Listen, "KMB", answers)

	assert.Equal(t, strings.Join([]string{
		"               right                      of  response  change  answered instead",
		"M    --        ────────────────────   0%   1         -",
		"B    -...      ━━━━━━━━━━━━━━━─────  77% 100     0.6 s     +57  6 (14)  D (9)",
		"K    -.-       ━━━━━━━━━━━━━━━━━━━─  97% 100     0.6 s          M (3)",
	}, "\n"), trimRight(ansi.Strip(l.view())))
}

func TestCharacterListWithoutTimes(t *testing.T) {
	l := newCharacterList(drill.Send, "K", []store.CharAnswer{{Char: "K"}})

	assert.Equal(t, strings.Join([]string{
		"               right                      of  change  keyed instead",
		"K    -.-       ────────────────────   0%   1",
	}, "\n"), trimRight(ansi.Strip(l.view())))
}

func TestCharacterListScrolls(t *testing.T) {
	var answers []store.CharAnswer
	for i, r := range koch.Order[:characterRows+2] {
		answers = append(answers, charAnswers(string(r), i, 1, "")...)
	}
	l := newCharacterList(drill.Listen, koch.Order, answers)
	last := l.characters[characterRows+1].Label + " "

	assert.True(t, l.scrolls())
	assert.Contains(t, l.view(), "1 to 17 of 19")
	l.scroll(-1)
	assert.Contains(t, l.view(), "1 to 17 of 19")
	for range 5 {
		l.scroll(1)
	}
	assert.Contains(t, l.view(), "3 to 19 of 19")
	assert.Contains(t, l.view(), "\n"+last)

	short := newCharacterList(drill.Listen, "KM", answers)
	short.scroll(1)
	assert.False(t, short.scrolls())
	assert.Zero(t, short.top)
}

func TestASpokenRowCountsOneInTheSingular(t *testing.T) {
	l := characterList{instead: "answered instead", characters: []stats.Character{{Label: "M", Right: 1, Answers: 2, Change: 1, Mistaken: []stats.Mistake{{Label: "K", Count: 1}}}}}
	assert.Equal(t, "M, mike, 50% of 2 answers, up 1 point. Answered instead: K, kilo, 1 time", l.spokenRow())
	l.characters[0].Change = -1
	assert.Contains(t, l.spokenRow(), ", down 1 point.")
}
