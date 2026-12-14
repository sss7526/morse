// Package code maps characters and prosigns to Morse patterns and encodes
// text into words of symbols.
//
// A pattern is a string of '.' (dit) and '-' (dah).
package code

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Symbol is one character or prosign and its pattern. Text holds the
// character itself, or the prosign name in angle brackets ("<AR>").
type Symbol struct {
	Text    string
	Pattern string
}

// Word is a run of symbols sent with character gaps between them.
type Word []Symbol

type entry struct {
	text    string
	pattern string
}

var characters = []entry{
	{"A", ".-"}, {"B", "-..."}, {"C", "-.-."}, {"D", "-.."}, {"E", "."},
	{"F", "..-."}, {"G", "--."}, {"H", "...."}, {"I", ".."}, {"J", ".---"},
	{"K", "-.-"}, {"L", ".-.."}, {"M", "--"}, {"N", "-."}, {"O", "---"},
	{"P", ".--."}, {"Q", "--.-"}, {"R", ".-."}, {"S", "..."}, {"T", "-"},
	{"U", "..-"}, {"V", "...-"}, {"W", ".--"}, {"X", "-..-"}, {"Y", "-.--"},
	{"Z", "--.."},

	{"0", "-----"}, {"1", ".----"}, {"2", "..---"}, {"3", "...--"}, {"4", "....-"},
	{"5", "....."}, {"6", "-...."}, {"7", "--..."}, {"8", "---.."}, {"9", "----."},

	{".", ".-.-.-"}, {",", "--..--"}, {"?", "..--.."}, {"'", ".----."},
	{"!", "-.-.--"}, {"/", "-..-."}, {"(", "-.--."}, {")", "-.--.-"},
	{"&", ".-..."}, {":", "---..."}, {";", "-.-.-."}, {"=", "-...-"},
	{"+", ".-.-."}, {"-", "-....-"}, {"_", "..--.-"}, {"\"", ".-..-."},
	{"$", "...-..-"}, {"@", ".--.-."},
}

// AR, AS, BT and KN share their patterns with +, &, = and (.
var prosigns = []entry{
	{"AR", ".-.-."},
	{"AS", ".-..."},
	{"BK", "-...-.-"},
	{"BT", "-...-"},
	{"CL", "-.-..-.."},
	{"CT", "-.-.-"},
	{"HH", "........"},
	{"KN", "-.--."},
	{"SK", "...-.-"},
	{"SN", "...-."},
	{"SOS", "...---..."},
}

var (
	characterIndex = index(characters)
	prosignIndex   = index(prosigns)
	patternIndex   = reverse(characters)
)

func index(entries []entry) map[string]string {
	m := make(map[string]string, len(entries))
	for _, e := range entries {
		m[e.text] = e.pattern
	}
	return m
}

func reverse(entries []entry) map[string]string {
	m := make(map[string]string, len(entries))
	for _, e := range entries {
		m[e.pattern] = e.text
	}
	return m
}

// Decode returns the character whose pattern is pattern. A pattern shared
// with a prosign decodes to the character.
func Decode(pattern string) (Symbol, bool) {
	text, ok := patternIndex[pattern]
	if !ok {
		return Symbol{}, false
	}
	return Symbol{Text: text, Pattern: pattern}, true
}

// Character returns the symbol for r. Lowercase letters fold to uppercase.
func Character(r rune) (Symbol, bool) {
	text := string(unicode.ToUpper(r))
	pattern, ok := characterIndex[text]
	if !ok {
		return Symbol{}, false
	}
	return Symbol{Text: text, Pattern: pattern}, true
}

// Prosign returns the symbol for the prosign name, given without angle
// brackets and in any case.
func Prosign(name string) (Symbol, bool) {
	name = strings.ToUpper(name)
	pattern, ok := prosignIndex[name]
	if !ok {
		return Symbol{}, false
	}
	return Symbol{Text: "<" + name + ">", Pattern: pattern}, true
}

// Characters returns every character symbol: letters, then digits, then
// punctuation.
func Characters() []Symbol {
	return symbols(characters, "", "")
}

// Prosigns returns every prosign symbol in alphabetical order.
func Prosigns() []Symbol {
	return symbols(prosigns, "<", ">")
}

func symbols(entries []entry, prefix, suffix string) []Symbol {
	out := make([]Symbol, len(entries))
	for i, e := range entries {
		out[i] = Symbol{Text: prefix + e.text + suffix, Pattern: e.pattern}
	}
	return out
}

// Encode splits text into words. Whitespace separates words, letters fold to
// uppercase, and a name in angle brackets, such as <AR>, encodes a prosign.
// The error names the first rune or prosign the table lacks and its byte
// offset in text.
func Encode(text string) ([]Word, error) {
	var (
		words []Word
		word  Word
	)
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		switch {
		case unicode.IsSpace(r):
			if len(word) > 0 {
				words = append(words, word)
				word = nil
			}
		case r == '<':
			end := strings.IndexByte(text[i:], '>')
			if end < 0 {
				return nil, fmt.Errorf("code: unterminated prosign at byte %d", i)
			}
			name := text[i+1 : i+end]
			sym, ok := Prosign(name)
			if !ok {
				return nil, fmt.Errorf("code: unknown prosign <%s> at byte %d", name, i)
			}
			word = append(word, sym)
			size = end + 1
		default:
			sym, ok := Character(r)
			if !ok {
				return nil, fmt.Errorf("code: %q at byte %d has no Morse code", r, i)
			}
			word = append(word, sym)
		}
		i += size
	}
	if len(word) > 0 {
		words = append(words, word)
	}
	return words, nil
}
