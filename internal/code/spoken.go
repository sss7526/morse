package code

import "strings"

// spokenNames holds how a screen reader says each letter and punctuation mark.
// The letters B, D, E, G, P and T sound alike in synthetic speech, so each
// letter carries its spelling word. A screen reader can be set to skip
// punctuation, so a mark is written as words.
var spokenNames = map[string]string{
	"A": "A, alfa", "B": "B, bravo", "C": "C, charlie", "D": "D, delta",
	"E": "E, echo", "F": "F, foxtrot", "G": "G, golf", "H": "H, hotel",
	"I": "I, india", "J": "J, juliett", "K": "K, kilo", "L": "L, lima",
	"M": "M, mike", "N": "N, november", "O": "O, oscar", "P": "P, papa",
	"Q": "Q, quebec", "R": "R, romeo", "S": "S, sierra", "T": "T, tango",
	"U": "U, uniform", "V": "V, victor", "W": "W, whiskey", "X": "X, xray",
	"Y": "Y, yankee", "Z": "Z, zulu",

	".": "period", ",": "comma", "?": "question mark", "'": "apostrophe",
	"!": "exclamation point", "/": "slash", "(": "open parenthesis",
	")": "close parenthesis", "&": "ampersand", ":": "colon", ";": "semicolon",
	"=": "equals", "+": "plus", "-": "hyphen", "_": "underscore",
	"\"": "quotation mark", "$": "dollar sign", "@": "at sign",
}

// Spoken returns what a screen reader says for a symbol's Text: a letter with
// its spelling word, a punctuation mark in words, and a prosign as its letters
// one by one with its meaning. Any other text, such as a digit, comes back as it
// is.
func Spoken(text string) string {
	if p, ok := prosignOf(text); ok {
		meaning := strings.NewReplacer(" (", ", ", ")", "").Replace(p.meaning)
		return Phonetic(text) + ", " + meaning
	}
	if name, ok := spokenNames[text]; ok {
		return name
	}
	return text
}

// Phonetic returns the short form of Spoken for spelling a word out: a letter's
// spelling word alone, and a prosign without its meaning.
func Phonetic(text string) string {
	if p, ok := prosignOf(text); ok {
		return "prosign " + strings.Join(strings.Split(p.name, ""), " ")
	}
	name := Spoken(text)
	if _, word, ok := strings.Cut(name, ", "); ok {
		return word
	}
	return name
}

// SpokenPattern returns pattern in words, such as "dah dit dit dit".
func SpokenPattern(pattern string) string {
	words := make([]string, 0, len(pattern))
	for _, element := range pattern {
		if element == Dah {
			words = append(words, "dah")
		} else {
			words = append(words, "dit")
		}
	}
	return strings.Join(words, " ")
}
