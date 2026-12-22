// Package code maps characters and prosigns to Morse patterns, encodes text
// into words of symbols, and decodes patterns back to characters.
//
// A pattern is a string of Dit and Dah characters.
package code

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Dit and Dah are the short and the long element of a pattern.
const (
	Dit = '.'
	Dah = '-'
)

// Unreadable stands for a keyed pattern that no character has.
const Unreadable = utf8.RuneError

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
	BT
	CL
	CT
	HH
	KN
	SK
	SN
	SOS
)

// prosigns is in alphabetical order. AR, AS, BT and KN share their patterns
// with +, &, = and (.
var prosigns = []prosign{
	{"AR", AR, ".-.-.", "end of message"},
	{"AS", AS, ".-...", "wait"},
	{"BK", BK, "-...-.-", "break, back to you"},
	{"BT", BT, "-...-", "new section"},
	{"CL", CL, "-.-..-..", "closing down"},
	{"CT", CT, "-.-.-", "start of message (also KA)"},
	{"HH", HH, "........", "error, sending again"},
	{"KN", KN, "-.--.", "go ahead, named station only"},
	{"SK", SK, "...-.-", "end of contact"},
	{"SN", SN, "...-.", "understood (also VE)"},
	{"SOS", SOS, "...---...", "distress call"},
}

var (
	characterByText    = keyBy(characters, func(e entry) string { return e.text })
	characterByPattern = keyBy(characters, func(e entry) string { return e.pattern })
	prosignByName      = keyBy(prosigns, func(p prosign) string { return p.name })
	prosignByChar      = keyBy(prosigns, func(p prosign) rune { return p.char })
)

type entry struct {
	text    string
	pattern string
}

// Symbol is one character or prosign and its pattern. Text holds the
// character, or for a prosign its rune (see AR). Label gives the text to
// show.
type Symbol struct {
	Text    string
	Pattern string
}

// Label returns the text that shows the symbol.
func (s Symbol) Label() string { return Label(s.Text) }

// Prosign reports whether the symbol is a prosign, which shows by name.
func (s Symbol) Prosign() bool { return s.Label() != s.Text }

// Rune returns the symbol's character, or a prosign's rune, and
// utf8.RuneError for a symbol with no text.
func (s Symbol) Rune() rune {
	r, _ := utf8.DecodeRuneInString(s.Text)
	return r
}

// Word is a run of symbols sent with character gaps between them.
type Word []Symbol

// Text returns the word's characters, with a prosign's rune for a prosign.
func (w Word) Text() string {
	var b strings.Builder
	for _, s := range w {
		b.WriteString(s.Text)
	}
	return b.String()
}

// Patterns returns the pattern of each symbol in the word.
func (w Word) Patterns() []string {
	out := make([]string, len(w))
	for i, s := range w {
		out[i] = s.Pattern
	}
	return out
}

// Runes returns the rune of each symbol in w.
func (w Word) Runes() []rune {
	out := make([]rune, len(w))
	for i, s := range w {
		out[i] = s.Rune()
	}
	return out
}

type prosign struct {
	name    string
	char    rune
	pattern string
	meaning string
}

func (p prosign) symbol() Symbol {
	return Symbol{Text: string(p.char), Pattern: p.pattern}
}

// Decode returns the character whose pattern is pattern. A pattern shared
// with a prosign decodes to the character.
func Decode(pattern string) (Symbol, bool) {
	e, ok := characterByPattern[pattern]
	if !ok {
		return Symbol{}, false
	}
	return Symbol{Text: e.text, Pattern: e.pattern}, true
}

// Spell returns the character each pattern stands for, or Unreadable.
func Spell(patterns []string) []rune {
	out := make([]rune, len(patterns))
	for i, p := range patterns {
		out[i] = Unreadable
		if sym, ok := Decode(p); ok {
			out[i] = sym.Rune()
		}
	}
	return out
}

// Character returns the symbol for r, a character or a prosign's rune.
// Lowercase letters fold to uppercase.
func Character(r rune) (Symbol, bool) {
	if p, ok := prosignByChar[r]; ok {
		return p.symbol(), true
	}
	e, ok := characterByText[string(unicode.ToUpper(r))]
	if !ok {
		return Symbol{}, false
	}
	return Symbol{Text: e.text, Pattern: e.pattern}, true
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

// Label returns the text that shows a symbol's Text: a prosign's letters for
// its rune, such as AR, and text itself otherwise.
func Label(text string) string {
	if p, ok := prosignOf(text); ok {
		return p.name
	}
	return text
}

// Meaning returns what a prosign stands for, given its symbol's Text. For =,
// the character that sends BT, it returns BT's name and meaning, and for any
// other text "".
func Meaning(text string) string {
	if p, ok := prosignOf(text); ok {
		return p.meaning
	}
	if text == "=" {
		bt := prosignByChar[BT]
		return bt.name + ", " + bt.meaning
	}
	return ""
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

// Transcribe writes text with each prosign as its name in angle brackets, as
// Encode reads it, and Unreadable as #, which has no Morse code.
func Transcribe(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r == Unreadable {
			b.WriteByte('#')
		} else if p, ok := prosignByChar[r]; ok {
			b.WriteString("<" + p.name + ">")
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// prosignOf returns the prosign whose rune is all of text.
func prosignOf(text string) (prosign, bool) {
	r, size := utf8.DecodeRuneInString(text)
	if size == 0 || size != len(text) {
		return prosign{}, false
	}
	p, ok := prosignByChar[r]
	return p, ok
}

// keyBy maps each item to the key that key gives it.
func keyBy[K comparable, T any](items []T, key func(T) K) map[K]T {
	m := make(map[K]T, len(items))
	for _, item := range items {
		m[key(item)] = item
	}
	return m
}
