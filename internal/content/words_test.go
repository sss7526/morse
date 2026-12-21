package content

import (
	"maps"
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

var letterOrder = usedOrder(Words)

func level(n int) []rune { return []rune(letterOrder[:n]) }

func TestWordsAreUppercaseLetters(t *testing.T) {
	word := regexp.MustCompile(`^[A-Z]{2,}$`)
	for _, w := range Words.All() {
		assert.Regexp(t, word, w)
	}
}

func TestWordsHaveNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, w := range Words.All() {
		assert.False(t, seen[w], "%s repeats", w)
		seen[w] = true
	}
}

func TestWordsCount(t *testing.T) {
	words := Words.All()

	require.Len(t, words, 1770)
	assert.Equal(t, "YOU", words[0])
	assert.Equal(t, "WOODS", words[len(words)-1])
}

func TestWordsUses(t *testing.T) {
	assert.True(t, Words.Uses('K'))
	assert.False(t, Words.Uses('k'))
	assert.False(t, Words.Uses('5'))
	assert.False(t, Words.Uses('.'))
}

func TestWordsStart(t *testing.T) {
	assert.Equal(t, 8, Words.Start(letterOrder))
	assert.Equal(t, 3, Words.Start("KMU"), "no level reaches minWords")
}

func TestWordsDrawSpellsOnlyWithChars(t *testing.T) {
	rng := testutil.Rand(1, 2)
	for range 1000 {
		w := Words.Draw(level(8), 'A', rng)
		assert.Regexp(t, `^[KMURESNA]+$`, w)
	}
}

func TestWordsDrawHoldsFavor(t *testing.T) {
	rng := testutil.Rand(1, 2)
	seen := map[string]int{}
	for range 200 {
		seen[Words.Draw(level(14), 'J', rng)]++
	}

	assert.ElementsMatch(t, []string{"JUST", "JAIL", "JUMP"}, slices.Collect(maps.Keys(seen)))
}

func TestWordsDrawFallsBackWithoutFavor(t *testing.T) {
	w := Words.Draw(level(8), '.', testutil.Rand(1, 2))

	assert.Regexp(t, `^[KMURESNA]+$`, w)
}

func TestWordsDrawWithNoWord(t *testing.T) {
	assert.Empty(t, Words.Draw([]rune("KM"), 'K', testutil.Rand(1, 2)))
}

func TestUsable(t *testing.T) {
	notM := func(r rune) bool { return r != 'M' }
	assert.Equal(t, "KUR", Usable("KMUR", notM))
	assert.Empty(t, Usable("", notM))
	assert.Empty(t, Usable("MM", notM))
	assert.Equal(t, "KMUR", Usable("KMUR", func(rune) bool { return true }), "the base order stays")
}
