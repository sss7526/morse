package content

import (
	"math/rand/v2"
	"slices"
)

// longestGenerated is the length of the longest callsign the generator
// makes: a two-letter prefix, a digit, three letters, and /P or /M.
const longestGenerated = 8

// Callsigns is the generator.
var Callsigns CallsignGen

// prefixes holds amateur prefixes in use, by country.
var prefixes = []string{
	"K", "N", "W", "AA", "AB", "AC", "AD", "AE", "AF", "AG", "AI", "AJ", "AK", // United States
	"KA", "KB", "KC", "KD", "KE", "KF", "KG", "KI", "KJ", "KK", "WA", "WB", "WD", // United States
	"VA", "VE", "VO", "VY", // Canada
	"G", "M", "GM", "GW", "GI", "MM", "MW", // United Kingdom
	"DA", "DB", "DC", "DD", "DF", "DG", "DH", "DJ", "DK", "DL", "DM", "DO", // Germany
	"F",                   // France
	"I", "IK", "IW", "IZ", // Italy
	"EA", "EB", "EC", // Spain
	"CT",                   // Portugal
	"PA", "PD", "PE", "PH", // Netherlands
	"ON",       // Belgium
	"SA", "SM", // Sweden
	"LA",       // Norway
	"OH",       // Finland
	"OZ",       // Denmark
	"SP", "SQ", // Poland
	"OK", "OL", // Czech Republic
	"OE",            // Austria
	"R", "RA", "UA", // Russia
	"UR", "UT", // Ukraine
	"JA", "JE", "JF", "JG", "JH", "JI", "JJ", "JK", "JL", "JM", "JN", "JO", "JP", "JQ", "JR", "JS", // Japan
	"VK",       // Australia
	"ZL",       // New Zealand
	"PU", "PY", // Brazil
	"LU", // Argentina
	"ZS", // South Africa
	"VU", // India
	"XE", // Mexico
}

// CallsignGen makes callsigns in real formats from a table of real amateur
// prefixes. Any match with an assigned callsign is coincidental.
type CallsignGen struct{}

// Uses reports whether r can appear in a callsign: A to Z, 0 to 9, or /.
func (CallsignGen) Uses(r rune) bool { return isLetter(r) || isDigit(r) || r == '/' }

// Start returns the first level n at which order[:n] holds a digit and
// spells a prefix, or len(order) when no level does. order holds only runes
// Uses accepts.
func (g CallsignGen) Start(order string) int { return firstLevel(order, g.draws) }

// Draw returns a callsign as callsign makes it.
func (g CallsignGen) Draw(chars []rune, favor rune, rng *rand.Rand) Item {
	return Item{Text: g.callsign(chars, favor, rng)}
}

// draws reports whether chars hold a digit and spell a prefix, so callsign
// has one to return.
func (CallsignGen) draws(chars []rune) bool {
	return slices.ContainsFunc(chars, isDigit) &&
		slices.ContainsFunc(prefixes, func(p string) bool { return spelledWith(p, chars) })
}

// holds reports whether callsign can put r, one of chars, in a callsign: a /
// needs P or M after it.
func (g CallsignGen) holds(chars []rune, r rune) bool {
	if r == '/' && !slices.Contains(chars, 'P') && !slices.Contains(chars, 'M') {
		return false
	}
	return g.Uses(r) && slices.Contains(chars, r)
}

// callsign returns a callsign spelled only with chars, holding favor when
// chars hold it. It returns "" when chars hold no digit or spell no prefix.
//
// The callsign is a prefix, a digit, and a suffix of one to three letters:
// two or three after a one-letter prefix or when favor is Q. The suffix never
// starts with Q, so it never reads as a Q-code. One callsign in ten, and
// every one when favor is /, ends in /P (portable) or /M (mobile).
func (CallsignGen) callsign(chars []rune, favor rune, rng *rand.Rand) string {
	usable := spelled(prefixes, chars)
	var digits, letters, firsts []rune
	for _, r := range chars {
		switch {
		case isDigit(r):
			digits = append(digits, r)
		case isLetter(r):
			letters = append(letters, r)
			if r != 'Q' {
				firsts = append(firsts, r)
			}
		}
	}
	if len(usable) == 0 || len(digits) == 0 {
		return ""
	}
	if !slices.Contains(chars, favor) {
		favor = 0
	}

	prefix := usable[rng.IntN(len(usable))]
	digit := digits[rng.IntN(len(digits))]
	if isDigit(favor) {
		digit = favor
	}
	lengths := []int{1, 2, 3}
	if len(prefix) == 1 || favor == 'Q' {
		lengths = []int{2, 3}
	}
	suffix := make([]rune, lengths[rng.IntN(len(lengths))])
	suffix[0] = firsts[rng.IntN(len(firsts))]
	for i := 1; i < len(suffix); i++ {
		suffix[i] = letters[rng.IntN(len(letters))]
	}
	if isLetter(favor) {
		first := 0
		if favor == 'Q' {
			first = 1
		}
		suffix[first+rng.IntN(len(suffix)-first)] = favor
	}

	call := prefix + string(digit) + string(suffix)
	if slices.Contains(chars, '/') && (favor == '/' || rng.IntN(10) == 0) {
		var ends []string
		for _, r := range "PM" {
			if slices.Contains(chars, r) {
				ends = append(ends, "/"+string(r))
			}
		}
		if len(ends) > 0 {
			call += ends[rng.IntN(len(ends))]
		}
	}
	return call
}
