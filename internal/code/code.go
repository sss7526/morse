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
// character: a prosign's is its rune (see AR), or = for BT. Label gives the
// text to show.
type Symbol struct {
	Text    string
	Pattern string
}

// Label returns the text that shows the symbol.
func (s Symbol) Label() string { return Label(s.Text) }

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

// The prosigns' runes, from the Unicode private use area. The drill engine
// keys courses and statistics by rune, and the progress file stores these,
// so each keeps its value.
const (
	AR rune = 0xE000 + iota
	AS
	BK
	CL
	CT
	HH
	KN
	SK
	SN
	SOS
)

type prosign struct {
	name    string
	char    rune
	pattern string
	meaning string
}

// prosigns is in alphabetical order. AR, AS, BT and KN share their patterns
// with +, &, = and (. BT is the character =.
var prosigns = []prosign{
	{"AR", AR, ".-.-.", "end of message"},
	{"AS", AS, ".-...", "wait"},
	{"BK", BK, "-...-.-", "break, back to you"},
	{"BT", '=', "-...-", "new section"},
	{"CL", CL, "-.-..-..", "closing down"},
	{"CT", CT, "-.-.-", "start of message (also KA)"},
	{"HH", HH, "........", "error, sending again"},
	{"KN", KN, "-.--.", "go ahead, named station only"},
	{"SK", SK, "...-.-", "end of contact"},
	{"SN", SN, "...-.", "understood (also VE)"},
	{"SOS", SOS, "...---...", "distress call"},
}

var (
	characterIndex = index(characters)
	patternIndex   = reverse(characters)
	prosignByName  = map[string]prosign{}
	prosignByChar  = map[rune]prosign{}
)

func init() {
	for _, p := range prosigns {
		prosignByName[p.name] = p
		prosignByChar[p.char] = p
	}
}

func (p prosign) symbol() Symbol {
	return Symbol{Text: string(p.char), Pattern: p.pattern}
}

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

// DecodeProsign returns the prosign whose pattern is pattern.
func DecodeProsign(pattern string) (Symbol, bool) {
	for _, p := range prosigns {
		if p.pattern == pattern {
			return p.symbol(), true
		}
	}
	return Symbol{}, false
}

// Character returns the symbol for r, a character or a prosign's rune.
// Lowercase letters fold to uppercase.
func Character(r rune) (Symbol, bool) {
	if p, ok := prosignByChar[r]; ok {
		return p.symbol(), true
	}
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
	p, ok := prosignByName[strings.ToUpper(name)]
	if !ok {
		return Symbol{}, false
	}
	return p.symbol(), true
}

// ProsignNames returns every prosign's name, without angle brackets, in
// alphabetical order.
func ProsignNames() []string {
	out := make([]string, len(prosigns))
	for i, p := range prosigns {
		out[i] = p.name
	}
	return out
}

// Label returns the text that shows a symbol's Text: a prosign's name in
// angle brackets for its rune, such as <AR>, and text itself otherwise.
func Label(text string) string {
	if r, ok := prosignRune(text); ok {
		return "<" + prosignByChar[r].name + ">"
	}
	return text
}

// Meaning returns what a prosign stands for, given its symbol's Text, or ""
// for any other text. The meaning of =, which shows as itself, starts with
// BT's name.
func Meaning(text string) string {
	if r, ok := prosignRune(text); ok {
		return prosignByChar[r].meaning
	}
	if bt := prosignByChar['=']; text == "=" {
		return bt.name + ", " + bt.meaning
	}
	return ""
}

// prosignRune returns the rune text holds when it is a single prosign rune.
func prosignRune(text string) (rune, bool) {
	r, size := utf8.DecodeRuneInString(text)
	if size == 0 || size != len(text) || r == '=' {
		return 0, false
	}
	_, ok := prosignByChar[r]
	return r, ok
}

// Characters returns every character symbol: letters, then digits, then
// punctuation.
func Characters() []Symbol {
	out := make([]Symbol, len(characters))
	for i, e := range characters {
		out[i] = Symbol{Text: e.text, Pattern: e.pattern}
	}
	return out
}

// Prosigns returns every prosign symbol in alphabetical order.
func Prosigns() []Symbol {
	out := make([]Symbol, len(prosigns))
	for i, p := range prosigns {
		out[i] = p.symbol()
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
