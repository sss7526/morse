package content

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

func uniq(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}

func TestVocabularyLists(t *testing.T) {
	item := regexp.MustCompile(`^[A-Z0-9]+$`)
	assert.Len(t, QCodes.items, 20)
	assert.Len(t, Abbreviations.items, 47)

	seen := map[string]bool{}
	for _, v := range []Vocabulary{QCodes, Abbreviations} {
		for _, w := range v.items {
			assert.Regexp(t, item, w)
			assert.False(t, seen[w], "%s repeats", w)
			seen[w] = true
			assert.NotEmpty(t, v.meanings[w], w)
			for _, r := range w {
				assert.Contains(t, koch.Order, string(r), "%s holds %c, outside the course", w, r)
			}
			// The feedback's sent row: the label, the item spaced out, three
			// spaces and the meaning, inside the panel's 42 columns.
			row := "sent  " + strings.Join(strings.Split(w, ""), " ") + "   " + v.meanings[w]
			assert.LessOrEqual(t, utf8.RuneCountInString(row), 42, row)
		}
	}
	assert.NotContains(t, Abbreviations.items, "BK", "the character course teaches BK as a prosign")
	assert.NotContains(t, Abbreviations.items, "CL", "the character course teaches CL as a prosign")
}

func TestVocabularyUses(t *testing.T) {
	for _, r := range "QRSTZ" {
		assert.True(t, QCodes.Uses(r), "%c", r)
	}
	for _, r := range "AEW7q/" {
		assert.False(t, QCodes.Uses(r), "no Q-code holds %c", r)
	}
	assert.True(t, Abbreviations.Uses('7'))
	assert.False(t, Abbreviations.Uses('9'))
}

func TestVocabularyStart(t *testing.T) {
	assert.Equal(t, "KMURSNPTLZOYVGQHBX", usedOrder(QCodes))
	assert.Equal(t, 15, QCodes.Start(usedOrder(QCodes)), "Q is the 15th character the Q-codes use")
	assert.Equal(t, "KMURESNAPTLWIFOYVG5QH38B7CDX", usedOrder(Abbreviations))
	assert.Equal(t, 10, Abbreviations.Start(usedOrder(Abbreviations)))
	assert.Equal(t, 3, QCodes.Start("QRS"), "with fewer than minItems at every level, the course starts at its last")

	var entries []entry
	for _, r := range "ABCDEFGHIJKL" {
		entries = append(entries, entry{string(r), strings.ToLower(string(r))})
	}
	letters := newVocabulary(entries)
	assert.Equal(t, 10, letters.Start("ABCDEFGHIJKL"), "level n spells n one-letter items")
}

func TestVocabularyOrder(t *testing.T) {
	assert.Equal(t, "KMURSNPTLZOYVGQHBX", QCodes.Order(koch.Order), "every Q-code level brings a character an item uses")
	order := Abbreviations.Order(koch.Order)
	assert.Equal(t, "KMURESNAPTWIFOGLYV5H8BCQDX37", order)
	assert.Equal(t, 10, Abbreviations.Start(order))

	for _, v := range []Vocabulary{QCodes, Abbreviations} {
		order := []rune(v.Order(koch.Order))
		for n := v.Start(string(order)) + 1; n <= len(order); n++ {
			r := order[n-1]
			if r == '3' {
				assert.False(t, v.completes(order[:n-1], r), "3 and 7 spell only 73, so 3 waits a level for 7")
				continue
			}
			assert.True(t, v.completes(order[:n-1], r), "level %d brings %c, which an item spelled there holds", n, r)
		}
	}
}

func TestVocabularyDraw(t *testing.T) {
	chars := []rune(Abbreviations.Order(koch.Order)[:10])
	rng := testutil.Rand(1, 2)
	var drawn []string
	for range 200 {
		item := Abbreviations.Draw(chars, 'T', rng)
		w := item.Text
		require.NotEmpty(t, w)
		assert.True(t, spelledWith(w, chars), w)
		assert.Contains(t, w, "T", "Draw chooses among the items holding the favored character")
		drawn = append(drawn, w+": "+item.Meaning)
	}
	assert.ElementsMatch(t, []string{"ANT: antenna", "RPT: repeat, report", "RST: signal report", "TU: thank you"}, uniq(drawn), "every item holding T comes")
	assert.Empty(t, QCodes.Draw([]rune("KM"), 'M', rng))
	assert.Equal(t, Item{Text: "M"}, Abbreviations.Draw(chars, 'M', rng), "no item at level 10 holds M, so it comes alone")
}
