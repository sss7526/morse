package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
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

// nameLead is how long after a named key's press Morse may start. Orca takes half a
// second to say "return" at its usual rate, and 0.7 s at a slow one.
const nameLead = 700 * time.Millisecond

// speaker is a screen that a screen reader can use.
type speaker interface {
	// help returns the keys that work now, or nil while no line should come, as
	// when any key can be an answer.
	help() []key.Binding
}

// quieter is a screen that can have sound playing when a line comes.
type quieter interface {
	// quiet ends that sound.
	quiet()
}

// speaks reports whether the app writes lines for a screen reader and draws no
// screens.
func (c *Config) speaks() bool { return c.Say != nil }

// say adds sentences to the line the app writes once it has handled the message
// at hand, and does nothing while the app draws screens. It leaves out empty
// ones, and starts a sentence at each line break.
func (c *Config) say(sentences ...string) {
	if !c.speaks() {
		return
	}
	for _, text := range sentences {
		for line := range strings.Lines(text) {
			if s := sentence(line); s != "" {
				c.spoken = append(c.spoken, s)
			}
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

// noteNamed keeps the time of a press whose key a screen reader names by itself,
// such as Enter or Tab. The press of a character ends any name still spoken.
func (c *Config) noteNamed(press tea.KeyPressMsg) {
	c.named = time.Time{}
	if c.speaks() && strings.TrimSpace(press.Text) == "" {
		c.named = c.Now()
	}
}

// lead returns how long Morse that starts now should wait for the key's name to
// end: 0 while the app draws screens.
func (c *Config) lead() time.Duration {
	if c.named.IsZero() {
		return 0
	}
	return max(0, nameLead-c.Now().Sub(c.named))
}

// speechKey answers a press of the keys that say s's keys or the last line
// again, once s is quiet. It reports false for any other key, for one that s has
// bound itself, and while s has no help to give. A held key speaks once. The keys
// leave the last line as it was, such as the prompt of a Send drill.
func (c *Config) speechKey(s screen, press tea.KeyPressMsg) bool {
	sp, ok := s.(speaker)
	if !ok || !c.speaks() {
		return false
	}
	bindings := sp.help()
	if bindings == nil || key.Matches(press, bindings...) || !key.Matches(press, speechKeys.again, speechKeys.keys) {
		return false
	}
	if press.IsRepeat {
		return true
	}
	if q, ok := s.(quieter); ok {
		q.quiet()
	}
	if key.Matches(press, speechKeys.again) {
		c.say(c.line)
		return true
	}
	again := speechKeys.again
	for _, b := range bindings {
		if b.Enabled() && slices.Contains(b.Keys(), again.Keys()[0]) {
			again.SetEnabled(false)
		}
	}
	last := c.line
	c.say(spokenHelp(append(bindings, again)...)...)
	c.writeLine()
	c.line = last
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

// spokenCourse says where course stands: its level, or the learner's callsigns
// for My calls, its accuracy over the latest answers, and the character that
// keeps the next one locked.
func spokenCourse(cfg *Config, course drill.Course) string {
	s := cfg.Progress.Standing(course)
	text := levelOf(s)
	if course.Material == drill.MyCalls {
		if cfg.Settings.Calls().Empty() {
			return "add your callsign and contacts in the settings"
		}
		text = spokenCalls(cfg)
	}
	right, total := s.Accuracy()
	switch {
	case total > 0:
		text += ", " + percent(right, total)
	case !cfg.Progress.Started(course):
		text += ", not started"
	}
	if h, held := cfg.Progress.Held(course); held {
		text += fmt.Sprintf(", %s has %d of the %d right answers it needs", code.Spoken(string(h.Char)), h.Right, h.Needs)
	}
	return text
}

// spokenLabel says the character or prosign that label shows, or "no character"
// for the label of an unreadable one.
func spokenLabel(label string) string {
	if label == typedLabel(code.Unreadable) {
		return "no character"
	}
	if sym, ok := code.Prosign(label); ok {
		return code.Spoken(sym.Text)
	}
	return code.Spoken(label)
}

// spokenTime says d in hours and minutes.
func spokenTime(d time.Duration) string {
	minutes := int(d.Minutes())
	switch {
	case d > 0 && minutes == 0:
		return "less than a minute"
	case minutes < 60:
		return count(minutes, "minute")
	case minutes%60 == 0:
		return count(minutes/60, "hour")
	}
	return count(minutes/60, "hour") + " and " + count(minutes%60, "minute")
}

// spokenSeconds says d in seconds.
func spokenSeconds(d time.Duration) string {
	if d == time.Second {
		return "1 second"
	}
	return fmt.Sprintf("%g seconds", d.Seconds())
}

// spell separates the characters of text, so that a screen reader says each.
func spell(text string) string {
	names := make([]string, 0, len(text))
	for _, r := range text {
		if unicode.IsSpace(r) {
			names = append(names, "space")
		} else if unicode.IsLetter(r) {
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

// spokenWord returns what to say for one word, which may end in punctuation. A
// character that an error quotes speaks as itself.
func spokenWord(word string) string {
	stem, end := word, ""
	if n := len(word) - 1; n > 0 && strings.ContainsAny(word[n:], ".,;:?!") {
		stem, end = word[:n], word[n:]
	}
	if quoted := []rune(stem); len(quoted) == 3 && quoted[0] == '"' && quoted[2] == '"' {
		stem = string(quoted[1])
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
