// Package content holds the items the word-like materials play: a word
// list, a callsign generator, the learner's own callsigns, and lists of
// Q-codes and abbreviations.
package content

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// Item is one drawn item of a material.
type Item struct {
	// Text holds the item's words, joined by single spaces.
	Text string
	// Meaning says what the item stands for, or is "".
	Meaning string
}

// Usable returns the characters of base that uses accepts, in base's order.
func Usable(base string, uses func(rune) bool) string {
	return strings.Map(func(r rune) rune {
		if uses(r) {
			return r
		}
		return -1
	}, base)
}

// start serves Start for WordList and Vocabulary, with least items.
func start(items []string, order string, least int) int {
	return firstLevel(order, func(chars []rune) bool { return len(spelled(items, chars)) >= least })
}

// firstLevel returns the first level n at which ready(order[:n]) reports
// true, or len(order) when no level does.
func firstLevel(order string, ready func(chars []rune) bool) int {
	runes := []rune(order)
	for n := 1; n <= len(runes); n++ {
		if ready(runes[:n]) {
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

// spelledWith reports whether every character of w is in chars.
func spelledWith(w string, chars []rune) bool {
	for _, r := range w {
		if !slices.Contains(chars, r) {
			return false
		}
	}
	return true
}

func isLetter(r rune) bool { return 'A' <= r && r <= 'Z' }

func isDigit(r rune) bool { return '0' <= r && r <= '9' }
