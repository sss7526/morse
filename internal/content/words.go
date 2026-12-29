package content

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// minWords is the fewest words a level must spell for the words course to
// start there.
const minWords = 30

// leastHolding is how many words must hold a letter, spelled with it and the
// letters before it, for the letter to join the words course. A session of 50
// words asks for the newest letter about ten times, so with fewer the same
// words keep coming back.
const leastHolding = 10

// Words holds common English words, adapted from FrequencyWords.
var Words = WordList{words: frequencyWords}

// WordList is a list of uppercase words, most frequent first.
type WordList struct{ words []string }

// Uses reports whether r can appear in a word: an uppercase letter.
func (WordList) Uses(r rune) bool { return isLetter(r) }

// Start returns the first level n at which order[:n] spells at least
// minWords words, or len(order) when no level does. order holds only runes
// Uses accepts.
func (l WordList) Start(order string) int { return start(l.words, order, minWords) }

// Order returns the letters of base. Up to the start level they keep base's
// order. Each later level takes the earliest letter left in base that
// leastHolding words can ask, or the earliest left when none is.
func (l WordList) Order(base string) string {
	letters := []rune(Usable(base, l.Uses))
	n := l.Start(string(letters))
	return extend(slices.Clone(letters[:n]), letters[n:], func(chars []rune, r rune) bool {
		return l.holding(chars, r) >= leastHolding
	})
}

// Draw returns a word spelled only with chars, chosen uniformly among those
// holding favor, or among all it can spell when none holds favor. It returns
// the zero Item when chars spell no word.
func (l WordList) Draw(chars []rune, favor rune, rng *rand.Rand) Item {
	return Item{Text: draw(l.words, chars, favor, rng)}
}

// holding counts the words that hold r and are spelled with chars and r.
func (l WordList) holding(chars []rune, r rune) int {
	n := 0
	for _, w := range spelled(l.words, append(slices.Clone(chars), r)) {
		if strings.ContainsRune(w, r) {
			n++
		}
	}
	return n
}
