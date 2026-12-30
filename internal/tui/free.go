package tui

import (
	"fmt"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/timing"
)

const freeLabel = "Free keying"

// The free keying panel holds textLines lines of textWidth columns. The lines
// under it keep freeWidth columns, so the centered screen stays in place as
// their text changes.
const (
	textWidth = 64
	textLines = 7
	freeWidth = 78
)

// spokenKeyed is how many of the latest words Enter says to a learner who uses a
// screen reader.
const spokenKeyed = 30

// timingLines is how many lines the compact layout keeps for the timing.
const timingLines = 3

// charEndMsg arrives when the character being keyed would end. One scheduled
// before a later mark comes too early, and Flush then returns nothing.
type charEndMsg struct{}

// freeScreen shows how the learner's keying reads by the standard proportions.
// It has no prompt and saves nothing.
type freeScreen struct {
	cfg       *Config
	durations timing.Durations
	keys      *keyState
	text      keyedText
	// last is the pattern of the character that ended last.
	last string
	// unread is set from a press until the character it ends in is read, and
	// asked while a learner who pressed Enter waits for that.
	unread, asked bool
}

func newFree(cfg *Config) (*freeScreen, error) {
	settings := cfg.Settings
	settings.Keyer = cfg.keyer()
	durations, err := settings.SpeedFor(drill.Send).Durations()
	if err != nil {
		return nil, err
	}
	keys, err := newKeyState(settings, durations, cfg.Progress.Profile(), keyer.ReadText)
	if err != nil {
		return nil, err
	}
	keys.record(cfg, durations)
	cfg.Log.Record("session", "course", "free keying", "keyer", settings.Keyer)
	f := &freeScreen{cfg: cfg, durations: durations, keys: keys}
	f.resize()
	return f, nil
}

func (f *freeScreen) init() tea.Cmd {
	f.measure()
	k := f.keys.bindings
	f.cfg.say(freeLabel, f.keys.keying.Kind().Label()+": "+strings.Join(spokenHelp(k.straight, k.dit, k.dah), ", "),
		"Enter says what you keyed", "Tab clears it", "Escape opens the menu")
	return f.keys.attach(f.cfg)
}

func (f *freeScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	if f.cfg.Sound == nil && needsSound(drill.Send, f.keys.keying.Kind()) {
		// The menu's own line about the sound goes once the sound returns.
		m := f.leave()
		m.notice = fmt.Sprintf("Free keying ended: the audio stopped (%v).", f.cfg.SoundError)
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.resize()
	case tea.KeyPressMsg:
		return f.press(msg)
	case tea.KeyReleaseMsg:
		return f, f.release(msg)
	case elementMsg:
		if msg.paddle != f.keys.paddle() {
			return f, nil
		}
		f.keys.log.Record("element", "sends", keyLabel(msg.e))
		f.add(f.keys.keying.Element(msg.e, f.cfg.Now()))
		return f, tea.Batch(waitElement(msg.paddle), f.charEnd())
	case charEndMsg:
		c, ok := f.keys.keying.Flush(f.cfg.Now())
		f.add(c, ok)
		if ok {
			if f.asked {
				f.cfg.say(f.spoken()...)
			}
			f.unread, f.asked = false, false
		}
	}
	return f, nil
}

func (f *freeScreen) press(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	switch {
	case msg.IsRepeat:
		return f, nil
	case key.Matches(msg, freeKeys.back):
		return f.leave(), nil
	case key.Matches(msg, freeKeys.clear):
		f.keys.reset(f.cfg.sound())
		f.text.clear()
		f.last = ""
		f.unread, f.asked = false, false
		f.cfg.say("Cleared")
		return f, nil
	case f.cfg.speaks() && key.Matches(msg, freeKeys.read):
		// The keying still sounds, or its last character has yet to end. A second
		// press waits no longer.
		if f.unread && !f.asked {
			f.asked = true
			return f, nil
		}
		f.quiet()
		f.unread, f.asked = false, false
		f.cfg.say(f.spoken()...)
		return f, nil
	}
	now := f.cfg.Now()
	e, ok := f.keys.hold(msg, f.cfg.releases, now)
	if ok {
		defer f.keys.noteKey(e, true)
		f.unread, f.asked = true, false
	}
	switch {
	case !ok:
	case e != 0:
		f.keys.paddle().Press(e)
	default:
		f.add(f.keys.keying.Down(now))
		f.cfg.sound().SetKey(true)
	}
	return f, nil
}

// quiet ends the sidetone and drops what the paddle has yet to send.
func (f *freeScreen) quiet() {
	f.cfg.sound().Stop()
	f.cfg.sound().SetKey(false)
	f.keys.resetPaddle()
}

// spoken says the latest words keyed and their timing.
func (f *freeScreen) spoken() []string {
	figures, _ := f.timing()
	if len(figures) == 0 {
		return []string{"Nothing keyed yet"}
	}
	names := strings.NewReplacer(" (", ", target ", ")", "", "inside", "gap inside a character",
		"letters", "gap between letters", "words", "gap between words")
	for i, text := range figures {
		figures[i] = names.Replace(text)
	}
	out := []string{"You keyed " + f.text.spoken(), figures[0]}
	if len(figures) > 1 {
		out = append(out, "In dits: "+strings.Join(figures[1:], "; "))
	}
	return out
}

func (f *freeScreen) release(msg tea.KeyReleaseMsg) tea.Cmd {
	e, ok := f.keys.letGo(msg)
	if ok {
		defer f.keys.noteKey(e, false)
	}
	switch {
	case !ok:
		return nil
	case e != 0:
		f.keys.paddle().Release(e)
		return nil
	}
	f.cfg.sound().SetKey(false)
	f.keys.keying.Up(f.cfg.Now())
	return f.charEnd()
}

// add shows c when ok reports a character that ended.
func (f *freeScreen) add(c keyer.Char, ok bool) {
	if ok {
		f.noteChar(c)
		f.text.add(patternLabel(c.Pattern), c.WordStart)
		f.last = c.Pattern
	}
}

// charEnd schedules a charEndMsg for when the character being keyed would end.
func (f *freeScreen) charEnd() tea.Cmd {
	end, ok := f.keys.keying.Deadline()
	if !ok {
		return nil
	}
	return tick(end.Sub(f.cfg.Now()), charEndMsg{})
}

// measure finds the sound delay for the log. Nothing else here uses it.
func (f *freeScreen) measure() {
	if f.cfg.Log != nil {
		f.cfg.measureLatency()
	}
}

func (f *freeScreen) leave() *menu {
	f.measure()
	f.cfg.Log.Record("end", "course", "free keying")
	f.keys.noteStep(f.cfg.Log)
	f.keys.detach(f.cfg.sound())
	return newMenu(f.cfg, drill.Send)
}

// resize fits the text to the window.
func (f *freeScreen) resize() {
	width, lines := textWidth, textLines
	if f.cfg.compact() {
		width = min(width, f.cfg.columns())
		// The title, a blank line, the marks and the caption take a line each.
		const others = 4 + timingLines
		lines = max(1, min(lines, f.cfg.height-others-lipgloss.Height(f.helpText())))
	}
	f.text.fit(width, lines)
}

func (f *freeScreen) view() (string, *tea.Cursor) {
	figures, caption := f.timing()
	if f.cfg.compact() {
		return f.compactView(figures), nil
	}
	lineStyle := lipgloss.NewStyle().Width(freeWidth).Align(lipgloss.Center)
	timed := ansi.Truncate(strings.Join(figures, "  "), freeWidth, "…")
	return lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render(drill.Send.Label()+" · "+freeLabel)+"   "+f.keys.keying.Kind().Label(),
		"",
		panelStyle.Width(textWidth+6).Height(textLines+4).Align(lipgloss.Left, lipgloss.Top).
			Render(keyStyle.Render(strings.Join(f.text.lines, "\n"))),
		"",
		lineStyle.Render(f.marks(textWidth)),
		"",
		lineStyle.Render(timed),
		lineStyle.Render(dimStyle.Render(caption)),
		"",
		f.helpText(),
	), nil
}

// compactView draws the screen in the compact layout, where the text has no
// border, the timing wraps and its caption is shorter.
func (f *freeScreen) compactView(figures []string) string {
	width := f.cfg.columns()
	line := lipgloss.NewStyle().Width(width).Align(lipgloss.Center)
	caption := ""
	if len(figures) > 0 {
		caption = "in dits, with the target in brackets"
	}
	heading := titleStyle.Render(freeLabel) + "   " + f.keys.keying.Kind().Label()
	return lipgloss.JoinVertical(lipgloss.Center,
		heading,
		lipgloss.NewStyle().Width(width).Height(f.text.height).Render(keyStyle.Render(strings.Join(f.text.lines, "\n"))),
		"",
		line.Render(f.marks(width)),
		line.Height(timingLines).Render(clip(flow(figures, "  ", width), width, timingLines)),
		line.Render(dimStyle.Render(caption)),
		f.helpText(),
	)
}

func (f *freeScreen) helpText() string { return helpLine(f.cfg.columns(), f.help()...) }

func (f *freeScreen) help() []key.Binding {
	k := f.keys.bindings
	bindings := []key.Binding{k.straight, k.dit, k.dah}
	if f.cfg.speaks() {
		bindings = append(bindings, freeKeys.read)
	}
	return append(bindings, freeKeys.clear, freeKeys.back)
}

// marks shows the marks of the character being keyed, or those of the last
// one and what they read as, in up to width columns.
func (f *freeScreen) marks(width int) string {
	if keyed := f.keys.keying.Partial(); keyed != "" {
		return ansi.Truncate(keyed, width, "…")
	}
	if f.last == "" {
		return dimStyle.Render("start keying")
	}
	label := "   " + patternLabel(f.last)
	return dimStyle.Render(ansi.Truncate(f.last, width-lipgloss.Width(label), "…")) + keyStyle.Render(label)
}

// timing sets the learner's speed, dah and gaps beside their targets, with a
// caption that says so. A paddle's keyer times the dahs and the gaps inside
// characters, and sends at the set speed. Both are empty before the first
// character.
func (f *freeScreen) timing() (figures []string, caption string) {
	if f.last == "" {
		return nil, ""
	}
	t := f.keys.keying.Timing()
	letter, word := float64(f.durations.CharGap)/float64(f.durations.Dit), float64(f.durations.WordGap)/float64(f.durations.Dit)
	set := f.cfg.Settings.SpeedFor(drill.Send).WPM
	figures = []string{fmt.Sprintf("%g WPM", set)}
	caption = "gaps in dits, with the target in brackets"
	if f.keys.keying.Kind() == keyer.Straight {
		figures = []string{fmt.Sprintf("%.0f WPM (%g)", timing.WPM(t.Dit), set)}
		figures = append(figures, besideTarget("dah", t.Dah, timing.DahDits)...)
		figures = append(figures, besideTarget("inside", t.Inside, 1)...)
		caption = "dahs and gaps in dits, with the target in brackets"
	}
	figures = append(figures, besideTarget("letters", t.Letter, letter)...)
	figures = append(figures, besideTarget("words", t.Word, word)...)
	return figures, caption
}

// keyedText holds the latest lines of the text, height at most, each up to width
// columns.
type keyedText struct {
	width, height int
	lines         []string
	// keyed holds all of the text, which fit lays out again.
	keyed []keyedLabel
}

// keyedLabel is what one keyed character reads as.
type keyedLabel struct {
	label     string
	wordStart bool
}

// fit lays the text out in up to height lines of up to width columns.
func (t *keyedText) fit(width, height int) {
	t.width, t.height, t.lines = width, height, nil
	for _, k := range t.keyed {
		t.lay(k)
	}
}

// spoken says the last spokenKeyed words, with a prosign, a punctuation mark or an
// unreadable character by its name.
func (t *keyedText) spoken() string {
	var text strings.Builder
	for _, k := range t.keyed {
		if k.wordStart {
			text.WriteByte(' ')
		}
		switch _, prosign := code.Prosign(k.label); {
		case k.label == typedLabel(code.Unreadable):
			text.WriteString(" unreadable ")
		case prosign:
			text.WriteString(" prosign " + spell(k.label) + " ")
		case unicode.IsPunct(rune(k.label[0])) || unicode.IsSymbol(rune(k.label[0])):
			text.WriteString(" " + code.Spoken(k.label) + " ")
		default:
			text.WriteString(k.label)
		}
	}
	words := strings.Fields(text.String())
	for i, w := range words {
		// A line would say what it stands for.
		if _, ok := spokenWords[w]; ok {
			words[i] = spell(w)
		}
	}
	return strings.Join(words[max(0, len(words)-spokenKeyed):], " ")
}

func (t *keyedText) clear() { t.lines, t.keyed = nil, nil }

// add appends label to the text, after a space when it starts a word.
func (t *keyedText) add(label string, wordStart bool) {
	k := keyedLabel{label, wordStart}
	t.keyed = append(t.keyed, k)
	t.lay(k)
}

// lay puts k at the end of the last line. A line that grows too long passes its
// last word on to a new line, or k alone when it holds a single word.
func (t *keyedText) lay(k keyedLabel) {
	if len(t.lines) == 0 {
		t.lines = []string{""}
	}
	last := len(t.lines) - 1
	line := t.lines[last]
	if k.wordStart && line != "" {
		line += " "
	}
	at := len(line)
	line += k.label
	if lipgloss.Width(line) <= t.width {
		t.lines[last] = line
		return
	}
	if space := strings.LastIndexByte(line, ' '); space >= 0 {
		at = space + 1
	}
	t.lines[last] = strings.TrimSuffix(line[:at], " ")
	t.lines = append(t.lines, line[at:])
	t.lines = t.lines[max(0, len(t.lines)-t.height):]
}

// patternLabel returns what a keyed pattern reads as: a character of the
// course's order, or else a prosign, or else any other character, and # for a
// pattern nothing has.
func patternLabel(pattern string) string {
	for _, r := range koch.Order + koch.Prosigns {
		if sym, ok := code.Character(r); ok && sym.Pattern == pattern {
			return sym.Label()
		}
	}
	if sym, ok := code.Decode(pattern); ok {
		return sym.Label()
	}
	return typedLabel(code.Unreadable)
}

// besideTarget returns "name yours (target)" with both in dits, or nothing
// while yours is 0.
func besideTarget(name string, yours, target float64) []string {
	if yours == 0 {
		return nil
	}
	return []string{fmt.Sprintf("%s %s (%s)", name, gapText(yours), strings.TrimSuffix(gapText(target), ".0"))}
}
