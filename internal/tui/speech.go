package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

// spokenWords gives the words a screen reader says for what the screens
// abbreviate, and for the keys that code.Spoken does not name.
var spokenWords = map[string]string{
	"WPM": "words per minute", "Hz": "hertz", "Esc": "Escape",
	"[": "left bracket", "]": "right bracket", "{": "left brace", "}": "right brace",
	"<": "less than", ">": "greater than", "\\": "backslash", "|": "vertical bar",
	"`": "backtick", "~": "tilde", "#": "number sign", "%": "percent sign",
	"^": "caret", "*": "asterisk", "…": "",
}

// speaker is a screen that a screen reader can use.
type speaker interface {
	// help returns the keys that work now, or nil while no line should come, as
	// when any key can be an answer.
	help() []key.Binding
}

// speaks reports whether the app writes lines for a screen reader and draws no
// screens.
func (c *Config) speaks() bool { return c.Say != nil }

// say adds sentences to the line the app writes once it has handled the message
// at hand, and does nothing while the app draws screens. It leaves out empty
// ones.
func (c *Config) say(sentences ...string) {
	if !c.speaks() {
		return
	}
	for _, s := range sentences {
		if s = sentence(s); s != "" {
			c.spoken = append(c.spoken, s)
		}
	}
}

// writeLine writes what the screens said as one line.
func (c *Config) writeLine() {
	if len(c.spoken) == 0 {
		return
	}
	c.line, c.spoken = strings.Join(c.spoken, " "), nil
	c.Say(c.line)
}

// speechKey answers a press of the keys that say s's keys or the last line
// again. It reports false for any other key, for one that s has bound itself, and
// while s has no help to give.
func (c *Config) speechKey(s screen, press tea.KeyPressMsg) bool {
	sp, ok := s.(speaker)
	if !ok || !c.speaks() || press.IsRepeat {
		return false
	}
	bindings := sp.help()
	switch {
	case bindings == nil || key.Matches(press, bindings...):
		return false
	case key.Matches(press, speechKeys.again):
		c.say(c.line)
	case key.Matches(press, speechKeys.keys):
		c.say(spokenHelp(append(bindings, speechKeys.again)...)...)
	default:
		return false
	}
	return true
}

// spokenHelp returns a sentence for each enabled binding with help text.
func spokenHelp(bindings ...key.Binding) []string {
	var out []string
	for _, b := range bindings {
		h := b.Help()
		if !b.Enabled() || h.Key == "" {
			continue
		}
		name := h.Key
		if len(name) > 1 {
			name = strings.ReplaceAll(name, "/", " or ")
		}
		out = append(out, name+" "+h.Desc)
	}
	return out
}

// spokenLevel says where course, whose standing is s, stands: its level and its
// accuracy over the latest answers.
func spokenLevel(cfg *Config, course drill.Course, s koch.Standing) string {
	text := levelOf(s)
	right, total := s.Accuracy()
	switch {
	case total > 0:
		text += ", " + percent(right, total)
	case !cfg.Progress.Started(course):
		text += ", not started"
	}
	return text
}

// spell separates the characters of text, so that a screen reader says each.
func spell(text string) string {
	names := make([]string, 0, len(text))
	for _, r := range text {
		if unicode.IsLetter(r) {
			names = append(names, string(unicode.ToUpper(r)))
		} else {
			names = append(names, code.Spoken(string(r)))
		}
	}
	return strings.Join(names, " ")
}

// sentence writes text as a screen reader should say it: without styling, with
// abbreviations and lone punctuation marks in words, a capital at the start and
// a period at the end. It returns "" for text with no words.
func sentence(text string) string {
	words := strings.Fields(ansi.Strip(text))
	for i, w := range words {
		words[i] = spokenWord(w)
	}
	text = strings.Join(strings.Fields(strings.Join(words, " ")), " ")
	if text == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(text)
	text = string(unicode.ToUpper(first)) + text[size:]
	if strings.ContainsAny(text[len(text)-1:], ".?!") {
		return text
	}
	return text + "."
}

// spokenWord returns what to say for one word, which may end in punctuation.
func spokenWord(word string) string {
	stem, end := word, ""
	if n := len(word) - 1; n > 0 && strings.ContainsAny(word[n:], ".,;:?!") {
		stem, end = word[:n], word[n:]
	}
	if name, ok := spokenWords[stem]; ok {
		return name + end
	}
	if _, size := utf8.DecodeRuneInString(stem); size == len(stem) && !unicode.IsLetter([]rune(stem)[0]) {
		return code.Spoken(stem) + end
	}
	if number, ok := strings.CutSuffix(stem, "%"); ok {
		return number + " percent" + end
	}
	return word
}
