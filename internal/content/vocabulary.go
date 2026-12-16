package content

import (
	_ "embed"
	"math/rand/v2"
	"slices"
	"strings"
)

// MinItems is the fewest items a level must spell for a Q-code or
// abbreviation course to start there.
const MinItems = 10

var (
	//go:embed qcodes.txt
	qcodesFile string
	//go:embed abbreviations.txt
	abbreviationsFile string
)

// Vocabulary is a list of operating shorthand, each item with its meaning.
type Vocabulary struct {
	items    []string
	meanings map[string]string
	// chars holds every character the items use.
	chars map[rune]bool
}

var (
	// QCodes holds the Q-codes of an ordinary contact.
	QCodes = parseVocabulary(qcodesFile)
	// Abbreviations holds the abbreviations of an ordinary contact.
	Abbreviations = parseVocabulary(abbreviationsFile)
)

// parseVocabulary reads one item per line: the item, a space, and its
// meaning.
func parseVocabulary(file string) Vocabulary {
	v := Vocabulary{meanings: map[string]string{}, chars: map[rune]bool{}}
	for line := range strings.Lines(file) {
		item, meaning, _ := strings.Cut(strings.TrimSpace(line), " ")
		if item == "" {
			continue
		}
		v.items = append(v.items, item)
		v.meanings[item] = meaning
		for _, r := range item {
			v.chars[r] = true
		}
	}
	return v
}

// All returns the items in list order.
func (v Vocabulary) All() []string { return slices.Clone(v.items) }

// Meaning returns what item stands for, or "" for an item the list lacks.
func (v Vocabulary) Meaning(item string) string { return v.meanings[item] }

// Uses reports whether some item holds r, so a course over the list covers
// only the characters its items use.
func (v Vocabulary) Uses(r rune) bool { return v.chars[r] }

// Start returns the first level n at which order[:n] spells at least
// MinItems items, or len(order) when no level does. order holds only runes
// Uses accepts.
func (v Vocabulary) Start(order string) int { return start(v.items, order, MinItems) }

// Draw returns an item spelled only with chars, chosen uniformly among those
// holding favor, or among all it can spell when none holds favor. It returns
// "" when chars spell no item.
func (v Vocabulary) Draw(chars []rune, favor rune, rng *rand.Rand) string {
	return draw(v.items, chars, favor, rng)
}
