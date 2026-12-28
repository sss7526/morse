package tui

import (
	"fmt"
	"strings"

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

var (
	textStyle = panelStyle.Width(textWidth+6).Height(textLines+4).Align(lipgloss.Left, lipgloss.Top)
	lineStyle = lipgloss.NewStyle().Width(freeWidth).Align(lipgloss.Center)
)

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
	return &freeScreen{cfg: cfg, durations: durations, keys: keys}, nil
}

func (f *freeScreen) init() tea.Cmd {
	f.measure()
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
		f.add(f.keys.keying.Flush(f.cfg.Now()))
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
		f.text, f.last = keyedText{}, ""
		return f, nil
	}
	now := f.cfg.Now()
	e, ok := f.keys.hold(msg, f.cfg.releases, now)
	if ok {
		defer f.keys.noteKey(e, true)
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

func (f *freeScreen) view() string {
	k := f.keys.bindings
	timed, caption := f.timing()
	return lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render(drill.Send.Label()+" · "+freeLabel)+"   "+f.keys.keying.Kind().Label(),
		"",
		textStyle.Render(keyStyle.Render(strings.Join(f.text.lines, "\n"))),
		"",
		lineStyle.Render(f.marks()),
		"",
		lineStyle.Render(timed),
		lineStyle.Render(dimStyle.Render(caption)),
		"",
		helpLine(k.straight, k.dit, k.dah, freeKeys.clear, freeKeys.back),
	)
}

// marks shows the marks of the character being keyed, or those of the last
// one and what they read as.
func (f *freeScreen) marks() string {
	if keyed := f.keys.keying.Partial(); keyed != "" {
		return ansi.Truncate(keyed, textWidth, "…")
	}
	if f.last == "" {
		return dimStyle.Render("start keying")
	}
	return dimStyle.Render(ansi.Truncate(f.last, textWidth, "…")) + "   " + keyStyle.Render(patternLabel(f.last))
}

// timing sets the learner's speed, dah and gaps beside their targets, with a
// caption that says so. A paddle's keyer times the dahs and the gaps inside
// characters, and sends at the set speed. Both are "" before the first
// character.
func (f *freeScreen) timing() (line, caption string) {
	if f.last == "" {
		return "", ""
	}
	t := f.keys.keying.Timing()
	letter, word := float64(f.durations.CharGap)/float64(f.durations.Dit), float64(f.durations.WordGap)/float64(f.durations.Dit)
	set := f.cfg.Settings.SpeedFor(drill.Send).WPM
	figures := []string{fmt.Sprintf("%g WPM", set)}
	caption = "gaps in dits, with the target in brackets"
	if f.keys.keying.Kind() == keyer.Straight {
		figures = []string{fmt.Sprintf("%.0f WPM (%g)", timing.WPM(t.Dit), set)}
		figures = append(figures, besideTarget("dah", t.Dah, timing.DahDits)...)
		figures = append(figures, besideTarget("inside", t.Inside, 1)...)
		caption = "dahs and gaps in dits, with the target in brackets"
	}
	figures = append(figures, besideTarget("letters", t.Letter, letter)...)
	figures = append(figures, besideTarget("words", t.Word, word)...)
	return ansi.Truncate(strings.Join(figures, "  "), freeWidth, "…"), caption
}

// keyedText holds the latest lines of the text, textLines at most, each up to
// textWidth columns.
type keyedText struct{ lines []string }

// add appends label to the last line, after a space when it starts a word. A
// line that grows too long passes its last word on to a new line, or label
// alone when it holds a single word.
func (t *keyedText) add(label string, wordStart bool) {
	if len(t.lines) == 0 {
		t.lines = []string{""}
	}
	last := len(t.lines) - 1
	line := t.lines[last]
	if wordStart && line != "" {
		line += " "
	}
	at := len(line)
	line += label
	if lipgloss.Width(line) <= textWidth {
		t.lines[last] = line
		return
	}
	if space := strings.LastIndexByte(line, ' '); space >= 0 {
		at = space + 1
	}
	t.lines[last] = strings.TrimSuffix(line[:at], " ")
	t.lines = append(t.lines, line[at:])
	t.lines = t.lines[max(0, len(t.lines)-textLines):]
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
