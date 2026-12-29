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

func TestWordsAreUppercaseLetters(t *testing.T) {
	word := regexp.MustCompile(`^[A-Z]{2,}$`)
	for _, w := range Words.words {
		assert.Regexp(t, word, w)
	}
}

func TestWordsHaveNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, w := range Words.words {
		assert.False(t, seen[w], "%s repeats", w)
		seen[w] = true
	}
}

func TestWordsCount(t *testing.T) {
	words := Words.words

	require.Len(t, words, 1770)
	assert.Equal(t, "YOU", words[0])
	assert.Equal(t, "WOODS", words[len(words)-1])
}

func TestWordsFitTheLongestAnswer(t *testing.T) {
	for _, w := range Words.words {
		assert.Less(t, len(w), MaxCallsign, "%s leaves no room for one more character", w)
	}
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

func TestWordsOrder(t *testing.T) {
	order := letterOrder

	assert.Equal(t, "KMURESNAPTLWIFOYJVGHBCDXZQ", order)
	assert.Equal(t, 8, Words.Start(order), "the first lesson stays")
	for n := Words.Start(order) + 1; n <= len(order); n++ {
		chars, r := level(order, n-1), rune(order[n-1])
		if r == 'Z' || r == 'Q' {
			assert.Less(t, Words.holding([]rune(order), r), leastHolding, "the whole list holds too few words with %c", r)
			continue
		}
		assert.GreaterOrEqual(t, Words.holding(chars, r), leastHolding, "level %d brings %c", n, r)
	}
}

func TestWordsOrderKeepsTheFirstLessonOfAnyBase(t *testing.T) {
	const base = "FAXLMZUGDIKHBJENRSCPVYWQOT"
	n := Words.Start(base)
	require.Equal(t, 13, n)
	require.Less(t, Words.holding(level(base, n-1), 'B'), leastHolding, "by the later rule B would wait")

	assert.Equal(t, base[:n], Words.Order(base)[:n])
}

func TestWordsDrawSpellsOnlyWithChars(t *testing.T) {
	rng := testutil.Rand(1, 2)
	for range 1000 {
		w := Words.Draw(level(letterOrder, 8), 'A', rng).Text
		assert.Regexp(t, `^[KMURESNA]+$`, w)
	}
}

func TestWordsDrawHoldsFavor(t *testing.T) {
	rng := testutil.Rand(1, 2)
	seen := map[string]int{}
	for range 200 {
		seen[Words.Draw([]rune("KMURESNAPTLWIJ"), 'J', rng).Text]++
	}

	assert.ElementsMatch(t, []string{"JUST", "JAIL", "JUMP"}, slices.Collect(maps.Keys(seen)))
}

func TestWordsDrawFallsBackWithoutFavor(t *testing.T) {
	w := Words.Draw(level(letterOrder, 8), '.', testutil.Rand(1, 2)).Text

	assert.Regexp(t, `^[KMURESNA]+$`, w)
}

func TestWordsDrawWithNoWord(t *testing.T) {
	assert.Empty(t, Words.Draw([]rune("KM"), 'K', testutil.Rand(1, 2)))
}
