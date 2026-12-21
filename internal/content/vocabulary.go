package content

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// minItems is the fewest items a level must spell for a Q-code or
// abbreviation course to start there.
const minItems = 10

var (
	// QCodes holds the Q-codes of an ordinary contact.
	QCodes = newVocabulary([]entry{
		{"QRG", "exact frequency"},
		{"QRK", "readability of signals"},
		{"QRL", "is this frequency in use?"},
		{"QRM", "interference from stations"},
		{"QRN", "static, natural noise"},
		{"QRO", "high power"},
		{"QRP", "low power"},
		{"QRQ", "send faster"},
		{"QRS", "send slower"},
		{"QRT", "stopping, closing down"},
		{"QRU", "nothing more for you"},
		{"QRV", "ready"},
		{"QRX", "stand by"},
		{"QRZ", "who is calling me?"},
		{"QSB", "fading signals"},
		{"QSK", "full break-in"},
		{"QSL", "receipt confirmed"},
		{"QSO", "a contact"},
		{"QSY", "change frequency"},
		{"QTH", "location"},
	})
	// Abbreviations holds the abbreviations of an ordinary contact.
	Abbreviations = newVocabulary([]entry{
		{"ABT", "about"},
		{"AGN", "again"},
		{"ANT", "antenna"},
		{"BCNU", "be seeing you"},
		{"CFM", "confirm"},
		{"CPY", "copy"},
		{"CQ", "calling any station"},
		{"CUL", "see you later"},
		{"DE", "from"},
		{"DR", "dear"},
		{"ES", "and"},
		{"FB", "fine business, excellent"},
		{"FER", "for"},
		{"GA", "good afternoon, go ahead"},
		{"GE", "good evening"},
		{"GL", "good luck"},
		{"GM", "good morning"},
		{"GN", "good night"},
		{"GUD", "good"},
		{"HI", "laughter"},
		{"HPE", "hope"},
		{"HR", "here"},
		{"HW", "how do you copy?"},
		{"K", "over, go ahead"},
		{"NR", "number"},
		{"NW", "now"},
		{"OM", "old man, an operator"},
		{"OP", "operator"},
		{"PSE", "please"},
		{"PWR", "power"},
		{"R", "received"},
		{"RIG", "radio equipment"},
		{"RPT", "repeat, report"},
		{"RST", "signal report"},
		{"SIG", "signal"},
		{"SRI", "sorry"},
		{"TNX", "thanks"},
		{"TU", "thank you"},
		{"UR", "your, you are"},
		{"VY", "very"},
		{"WKD", "worked"},
		{"WX", "weather"},
		{"XYL", "wife"},
		{"YL", "young lady, an operator"},
		{"73", "best regards"},
		{"88", "love and kisses"},
		{"5NN", "signal report 599"},
	})
)

// entry is an item of a vocabulary and its meaning.
type entry struct{ item, meaning string }

// Vocabulary is a list of operating shorthand, each item with its meaning.
type Vocabulary struct {
	items    []string
	meanings map[string]string
	chars    map[rune]bool
}

func newVocabulary(entries []entry) Vocabulary {
	v := Vocabulary{meanings: map[string]string{}, chars: map[rune]bool{}}
	for _, e := range entries {
		v.items = append(v.items, e.item)
		v.meanings[e.item] = e.meaning
		for _, r := range e.item {
			v.chars[r] = true
		}
	}
	return v
}

// Meaning returns what item stands for, or "" for an item the list lacks.
func (v Vocabulary) Meaning(item string) string { return v.meanings[item] }

// Uses reports whether some item holds r, so a course over the list covers
// only the characters its items use.
func (v Vocabulary) Uses(r rune) bool { return v.chars[r] }

// Start returns the first level n at which order[:n] spells at least
// minItems items, or len(order) when no level does. order holds only runes
// Uses accepts.
func (v Vocabulary) Start(order string) int { return start(v.items, order, minItems) }

// Order returns the characters of base that the items use. Up to the start
// level they keep base's order. Each later level takes the earliest
// character left in base that completes an item with the characters before
// it, or the earliest left when none does, so a new character waits for an
// item that can ask it.
func (v Vocabulary) Order(base string) string {
	used := []rune(Usable(base, v.Uses))
	n := v.Start(string(used))
	order, rest := slices.Clone(used[:n]), slices.Clone(used[n:])
	for len(rest) > 0 {
		i := max(0, slices.IndexFunc(rest, func(r rune) bool { return v.completes(order, r) }))
		order = append(order, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	return string(order)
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

// completes reports whether some item holds r and is spelled with chars and
// r.
func (v Vocabulary) completes(chars []rune, r rune) bool {
	with := append(slices.Clone(chars), r)
	return slices.ContainsFunc(v.items, func(w string) bool {
		return strings.ContainsRune(w, r) && spelledWith(w, with)
	})
}
