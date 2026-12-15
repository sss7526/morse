package content

import (
	"math/rand/v2"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const letterOrder = "KMURESNAPTLWIJZFOYVGQHBCDX"

func seeded() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) } // #nosec G404 -- tests need a repeatable sequence.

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
	assert.Equal(t, 3, Words.Start("KMU"), "no level reaches MinWords")
}

func TestDrawSpellsOnlyWithChars(t *testing.T) {
	rng := seeded()
	for range 1000 {
		w := Words.Draw(level(8), 'A', rng)
		assert.Regexp(t, `^[KMURESNA]+$`, w)
	}
}

func TestDrawHoldsFavor(t *testing.T) {
	rng := seeded()
	seen := map[string]int{}
	for range 200 {
		seen[Words.Draw(level(14), 'J', rng)]++
	}

	assert.ElementsMatch(t, []string{"JUST", "JAIL", "JUMP"}, keys(seen))
}

func TestDrawFallsBackWithoutFavor(t *testing.T) {
	w := Words.Draw(level(8), '.', seeded())

	assert.Regexp(t, `^[KMURESNA]+$`, w)
}

func TestDrawWithNoWord(t *testing.T) {
	assert.Empty(t, Words.Draw([]rune("KM"), 'K', seeded()))
}

func keys(m map[string]int) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
