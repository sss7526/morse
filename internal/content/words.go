package content

import (
	"math/rand/v2"
	"slices"
)

// minWords is the fewest words a level must spell for the words course to
// start there.
const minWords = 30

// Words holds common English words, adapted from FrequencyWords.
var Words = WordList{words: frequencyWords}

// WordList is a list of uppercase words, most frequent first.
type WordList struct{ words []string }

// All returns the list, most frequent first.
func (l WordList) All() []string { return slices.Clone(l.words) }

// Uses reports whether r can appear in a word: an uppercase letter.
func (WordList) Uses(r rune) bool { return isLetter(r) }

// Start returns the first level n at which order[:n] spells at least
// minWords words, or len(order) when no level does. order holds only runes
// Uses accepts.
func (l WordList) Start(order string) int { return start(l.words, order, minWords) }

// Draw returns a word spelled only with chars, chosen uniformly among those
// holding favor, or among all it can spell when none holds favor. It returns
// "" when chars spell no word.
func (l WordList) Draw(chars []rune, favor rune, rng *rand.Rand) string {
	return draw(l.words, chars, favor, rng)
}
