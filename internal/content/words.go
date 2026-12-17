// Package content holds the items the word-like materials play: an embedded
// word list, a callsign generator, the learner's own callsigns, and lists of
// Q-codes and abbreviations.
package content

import (
	_ "embed"
	"math/rand/v2"
	"slices"
	"strings"
)

// minWords is the fewest words a level must spell for the words course to
// start there.
const minWords = 30

//go:embed words.txt
var wordsFile string

// WordList is a list of uppercase words, most frequent first.
type WordList struct{ words []string }

// Words is the embedded list.
var Words = WordList{words: strings.Fields(wordsFile)}

// All returns the list, most frequent first.
func (l WordList) All() []string { return slices.Clone(l.words) }

// Uses reports whether r can appear in a word: an uppercase letter.
func (WordList) Uses(r rune) bool { return 'A' <= r && r <= 'Z' }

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

// Usable returns the characters of base that uses accepts, in base's order.
func Usable(base string, uses func(rune) bool) string {
	var b strings.Builder
	for _, r := range base {
		if uses(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// start serves Start for WordList and Vocabulary, with least items.
func start(items []string, order string, least int) int {
	runes := []rune(order)
	for n := 1; n <= len(runes); n++ {
		if len(spelled(items, runes[:n])) >= least {
			return n
		}
	}
	return len(runes)
}

// draw serves Draw for WordList and Vocabulary.
func draw(items []string, chars []rune, favor rune, rng *rand.Rand) string {
	pool := spelled(items, chars)
	if len(pool) == 0 {
		return ""
	}
	var holding []string
	for _, w := range pool {
		if strings.ContainsRune(w, favor) {
			holding = append(holding, w)
		}
	}
	if len(holding) > 0 {
		pool = holding
	}
	return pool[rng.IntN(len(pool))]
}

// spelled returns the items spelled only with chars, in list order.
func spelled(items []string, chars []rune) []string {
	var out []string
	for _, w := range items {
		if spelledWith(w, chars) {
			out = append(out, w)
		}
	}
	return out
}

func spelledWith(w string, chars []rune) bool {
	for _, r := range w {
		if !slices.Contains(chars, r) {
			return false
		}
	}
	return true
}
