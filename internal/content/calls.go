package content

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"unicode/utf8"
)

// MaxCallsign is the longest callsign a learner can enter. It equals the
// longest answer a drill takes for a whole item.
const MaxCallsign = 16

// ownShare is the chance that a draw returns the own callsign when the list
// also holds contacts.
const ownShare = 0.4

// CallList draws from the learner's own callsign and their contacts'.
type CallList struct {
	Own      string
	Contacts []string
}

// Empty reports whether the list holds no callsign.
func (l CallList) Empty() bool { return l.Own == "" && len(l.Contacts) == 0 }

// Uses reports whether r appears in a callsign on the list.
func (l CallList) Uses(r rune) bool {
	if strings.ContainsRune(l.Own, r) {
		return true
	}
	for _, c := range l.Contacts {
		if strings.ContainsRune(c, r) {
			return true
		}
	}
	return false
}

// Start returns the number of characters in order: every character is open
// from the start.
func (CallList) Start(order string) int { return utf8.RuneCountInString(order) }

// Draw returns a callsign on the list spelled only with chars: the own
// callsign with chance ownShare, and otherwise a contact holding favor, or
// any contact when none holds it. With only one of the two spelled with
// chars, it returns that one; with neither, the zero Item.
func (l CallList) Draw(chars []rune, favor rune, rng *rand.Rand) Item {
	own := l.Own != "" && spelledWith(l.Own, chars)
	var contacts, holding []string
	for _, c := range l.Contacts {
		if !spelledWith(c, chars) {
			continue
		}
		contacts = append(contacts, c)
		if strings.ContainsRune(c, favor) {
			holding = append(holding, c)
		}
	}
	switch {
	case len(contacts) == 0 && !own:
		return Item{}
	case len(contacts) == 0 || own && rng.Float64() < ownShare:
		return Item{Text: l.Own}
	case len(holding) > 0:
		return Item{Text: holding[rng.IntN(len(holding))]}
	}
	return Item{Text: contacts[rng.IntN(len(contacts))]}
}

// ParseCallsign returns s with surrounding spaces removed and its letters in
// capitals, or an error when the result is not a callsign: empty, longer
// than MaxCallsign, holding a character other than a letter, a digit or /,
// missing a letter or a digit, or with a / first, last or beside another /.
func ParseCallsign(s string) (string, error) {
	call := strings.ToUpper(strings.TrimSpace(s))
	if call == "" {
		return "", errors.New("callsign is empty")
	}
	if n := utf8.RuneCountInString(call); n > MaxCallsign {
		return "", fmt.Errorf("%s has %d characters, at most %d fit", call, n, MaxCallsign)
	}
	var letter, digit bool
	for _, r := range call {
		switch {
		case isLetter(r):
			letter = true
		case isDigit(r):
			digit = true
		case r != '/':
			return "", fmt.Errorf("%s: %q is not a letter, a digit or /", call, string(r))
		}
	}
	if !digit {
		return "", fmt.Errorf("%s has no digit", call)
	}
	if !letter {
		return "", fmt.Errorf("%s has no letter", call)
	}
	if strings.HasPrefix(call, "/") || strings.HasSuffix(call, "/") || strings.Contains(call, "//") {
		return "", fmt.Errorf("%s: a / needs a letter or digit on each side", call)
	}
	return call, nil
}
