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
)

// vocabularyOrder returns the characters of LCWO that v uses, in its order.
func vocabularyOrder(v Vocabulary) string {
	var b strings.Builder
	for _, r := range koch.LCWO {
		if v.Uses(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestVocabularyLists(t *testing.T) {
	item := regexp.MustCompile(`^[A-Z0-9]+$`)
	assert.Len(t, QCodes.All(), 20)
	assert.Len(t, Abbreviations.All(), 47)

	seen := map[string]bool{}
	for _, v := range []Vocabulary{QCodes, Abbreviations} {
		for _, w := range v.All() {
			assert.Regexp(t, item, w)
			assert.False(t, seen[w], "%s repeats", w)
			seen[w] = true
			assert.NotEmpty(t, v.Meaning(w), w)
			for _, r := range w {
				assert.Contains(t, koch.LCWO, string(r), "%s holds %c, outside the course", w, r)
			}
			// The feedback's sent row: the label, the item spaced out, three
			// spaces and the meaning, inside the panel's 42 columns.
			row := "sent  " + strings.Join(strings.Split(w, ""), " ") + "   " + v.Meaning(w)
			assert.LessOrEqual(t, utf8.RuneCountInString(row), 42, row)
		}
	}
	assert.NotContains(t, Abbreviations.All(), "BK", "the character course teaches BK as a prosign")
	assert.NotContains(t, Abbreviations.All(), "CL", "the character course teaches CL as a prosign")
}

func TestVocabularyStart(t *testing.T) {
	assert.Equal(t, "KMURSNPTLZOYVGQHBX", vocabularyOrder(QCodes))
	assert.Equal(t, 15, QCodes.Start(vocabularyOrder(QCodes)), "Q is the 15th character the Q-codes use")
	assert.Equal(t, "KMURESNAPTLWIFOYVG5QH38B7CDX", vocabularyOrder(Abbreviations))
	assert.Equal(t, 10, Abbreviations.Start(vocabularyOrder(Abbreviations)))
	assert.Equal(t, 3, QCodes.Start("QRS"), "with fewer than MinItems at every level, the course starts at its last")

	letters := parseVocabulary("A a\nB b\nC c\n\nD d\nE e\nF f\nG g\nH h\nI i\nJ j\nK k\nL l\n")
	assert.Equal(t, 10, letters.Start("ABCDEFGHIJKL"), "level n spells n one-letter items")
	assert.Len(t, letters.All(), 12, "a blank line holds no item")
	assert.Equal(t, "a", letters.Meaning("A"))
}

func TestVocabularyOrder(t *testing.T) {
	assert.Equal(t, "KMURSNPTLZOYVGQHBX", QCodes.Order(koch.LCWO), "every Q-code level brings a character an item uses")
	order := Abbreviations.Order(koch.LCWO)
	assert.Equal(t, "KMURESNAPTWIFOGLYV5H8BCQDX37", order)
	assert.Equal(t, 10, Abbreviations.Start(order))

	for _, v := range []Vocabulary{QCodes, Abbreviations} {
		order := []rune(v.Order(koch.LCWO))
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

func TestVocabularyDraw(t *testing.T) {
	chars := []rune(Abbreviations.Order(koch.LCWO)[:10])
	rng := seeded()
	var drawn []string
	for range 200 {
		w := Abbreviations.Draw(chars, 'T', rng)
		require.NotEmpty(t, w)
		assert.True(t, spelledWith(w, chars), w)
		assert.Contains(t, w, "T", "Draw chooses among the items holding the favored character")
		drawn = append(drawn, w)
	}
	assert.ElementsMatch(t, []string{"ANT", "RPT", "RST", "TU"}, uniq(drawn), "every item holding T comes")
	assert.Empty(t, QCodes.Draw([]rune("KM"), 'M', rng))
	assert.Equal(t, "M", Abbreviations.Draw(chars, 'M', rng), "no item at level 10 holds M, so it comes alone")
}

func uniq(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}

func TestVocabularyMeaning(t *testing.T) {
	assert.Equal(t, "interference from stations", QCodes.Meaning("QRM"))
	assert.Equal(t, "best regards", Abbreviations.Meaning("73"))
	assert.Equal(t, "who is calling me?", QCodes.Meaning("QRZ"))
	assert.Empty(t, QCodes.Meaning("73"))
	assert.Empty(t, Abbreviations.Meaning("NOPE"))
}
