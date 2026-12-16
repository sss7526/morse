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
	chars    map[rune]bool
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

// Order returns the characters of base that the items use. Up to the start
// level they keep base's order. Each later level takes the earliest
// character left in base that completes an item with the characters before
// it, or the earliest left when none does, so a new character waits for an
// item that can ask it.
func (v Vocabulary) Order(base string) string {
	var used []rune
	for _, r := range base {
		if v.Uses(r) {
			used = append(used, r)
		}
	}
	n := v.Start(string(used))
	order, rest := slices.Clone(used[:n]), slices.Clone(used[n:])
	for len(rest) > 0 {
		i := max(0, slices.IndexFunc(rest, func(r rune) bool { return v.completes(order, r) }))
		order = append(order, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	return string(order)
}

// completes reports whether some item holds r and is spelled with chars and
// r.
func (v Vocabulary) completes(chars []rune, r rune) bool {
	with := append(slices.Clone(chars), r)
	return slices.ContainsFunc(v.items, func(w string) bool {
		return strings.ContainsRune(w, r) && spelledWith(w, with)
	})
}

// Draw returns an item spelled only with chars, chosen uniformly among those
// holding favor. When no item chars spell holds favor, it returns favor
// alone, so every unlocked character gets asked; Abbreviations has no item
// for M before O joins, nor for 3 before 7. It returns "" when chars spell
// no item.
func (v Vocabulary) Draw(chars []rune, favor rune, rng *rand.Rand) string {
	item := draw(v.items, chars, favor, rng)
	if item != "" && !strings.ContainsRune(item, favor) {
		return string(favor)
	}
	return item
}
