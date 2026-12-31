package tui

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// slowStep is how long an update or a view takes before the log records it.
const slowStep = 50 * time.Millisecond

// stacked is an error that kept the stack of the panic behind it.
type stacked interface {
	error
	Stack() string
}

// noteError records err, met in the part of the program named in, and the stack
// of a panic behind it.
func (c *Config) noteError(in string, err error) {
	c.Log.Record("error", "in", in, "err", err)
	if s, ok := errors.AsType[stacked](err); ok {
		c.Log.Record("crash", "in", in, "err", err, "stack", s.Stack())
	}
}

// noteSound records the delay measureLatency found, how long the query took, and
// how the output has called for samples since the last record.
func (c *Config) noteSound(took time.Duration) {
	args := []any{"delay", c.delay, "query", took}
	if c.Meter != nil {
		calls, samples, wait := c.Meter.Take()
		args = append(args, "calls", calls, "max_samples", samples, "max_wait", wait)
	}
	c.Log.Record("sound", args...)
}

// noteChange records the settings that differ between before and after, by name
// alone for those settingValues leaves out.
func (c *Config) noteChange(before, after store.Settings) {
	var args []any
	was, is := settingValues(before), settingValues(after)
	for i := 0; i < len(is); i += 2 {
		if was[i+1] != is[i+1] {
			args = append(args, is[i], is[i+1])
		}
	}
	var unshown []string
	for name, changed := range map[string]bool{
		"callsign": before.Callsign != after.Callsign,
		"contacts": !slices.Equal(before.Contacts, after.Contacts),
		"keys":     before.StraightKey != after.StraightKey || before.DitKey != after.DitKey || before.DahKey != after.DahKey,
	} {
		if changed {
			unshown = append(unshown, name)
		}
	}
	if unshown != nil {
		slices.Sort(unshown)
		args = append(args, "unshown", strings.Join(unshown, " "))
	}
	if args != nil {
		c.Log.Record("change", args...)
	}
}

// noteSlow records step, an update for msg or a view, of s that began at start
// and has now run for slowStep or longer.
func (c *Config) noteSlow(step string, s screen, msg tea.Msg, start time.Time) {
	if c.Log == nil {
		return
	}
	if took := c.Now().Sub(start); took >= slowStep {
		c.Log.Record("slow", "step", step, "screen", fmt.Sprintf("%T", s), "msg_type", fmt.Sprintf("%T", msg), "took", took)
	}
}

// noteBackground records the kind of background the terminal reports, when it
// is new.
func (c *Config) noteBackground(msg tea.BackgroundColorMsg) {
	kind := "light"
	if msg.IsDark() {
		kind = "dark"
	}
	if kind != c.background {
		c.background = kind
		c.Log.Record("terminal", "background", kind)
	}
}

// noteCrash records a panic of the function that defers it, and lets the panic
// go on to Bubble Tea, which restores the terminal.
func noteCrash(log *diag.Log) {
	if r := recover(); r != nil {
		log.Record("crash", "in", "screen", "err", r, "stack", string(debug.Stack()))
		panic(r)
	}
}

// noteSession records the course the drill starts and where it stands.
func (d *drillScreen) noteSession() {
	d.cfg.Log.Record("session", append([]any{"course", d.course.Name()}, d.standingValues()...)...)
}

// notePrompt records the prompt that starts, and in Send whether its keys may be
// recorded.
func (d *drillScreen) notePrompt() {
	d.prompts++
	withheld := d.withheld()
	if d.keys != nil {
		d.keys.log = d.cfg.Log
		if withheld {
			d.keys.log = nil
		}
	}
	args := []any{"n", d.prompts, "intro", d.prompt.Intro}
	if withheld {
		args = append(args, "withheld", true)
	} else {
		args = append(args, "text", phraseText(d.prompt.Words))
	}
	d.cfg.Log.Record("prompt", args...)
}

// noteLamp notes how late a lamp edge came.
func (d *drillScreen) noteLamp() {
	if len(d.lampDue) > 0 {
		d.lampLate = max(d.lampLate, d.cfg.Now().Sub(d.lampDue[0]))
		d.lampDue = d.lampDue[1:]
	}
}

// noteAnswer records the last answer: what was asked, what came, and in Send
// how the marks were read.
func (d *drillScreen) noteAnswer() {
	if d.cfg.Log == nil {
		return
	}
	a := d.session.Answered()
	args := []any{"n", d.prompts, "right", !slices.Contains(a.Answers, false)}
	if d.missed != "" {
		args = append(args, "late", true)
	}
	switch {
	case d.withheld() || holdsCall(a.Text, d.cfg.Settings):
		args = append(args, "withheld", true)
	default:
		args = append(args, "text", a.Sent, "answer", a.Text)
		if len(a.Results) == 1 && a.Results[0].Response > 0 {
			args = append(args, "response", a.Results[0].Response)
		}
		if d.keys != nil {
			args = append(args, d.keyedValues()...)
			args = append(args, d.paddleValues()...)
		}
	}
	if d.course.Skill == drill.Flash {
		args = append(args, "lamp_late", d.lampLate)
	}
	if a.Next != a.Level {
		args = append(args, "level", a.Next)
	}
	d.cfg.Log.Record("answer", args...)
}

// noteEnd records the session's score and where the course stands after it.
func (d *drillScreen) noteEnd() {
	right, answered := d.session.Score()
	args := []any{"course", d.course.Name(), "answered", answered, "right", right}
	d.cfg.Log.Record("end", append(args, d.standingValues()...)...)
	for _, t := range d.tallies {
		d.cfg.Log.Record("summary", t.values()...)
	}
	if d.keys != nil {
		d.keys.noteStep(d.cfg.Log)
	}
}

// withheld reports whether the log leaves the prompt out: it holds a callsign
// from the settings, or could.
func (d *drillScreen) withheld() bool {
	return d.course.Material == drill.MyCalls || slices.ContainsFunc(d.prompt.Words, func(w code.Word) bool {
		return holdsCall(w.Text(), d.cfg.Settings)
	})
}

// standingValues returns where the course stands, and in Send what the drills
// have learned of the learner's keying.
func (d *drillScreen) standingValues() []any {
	s := d.session.Standing()
	right, window := s.Accuracy()
	values := []any{"level", s.Level, "window", fmt.Sprintf("%d/%d", right, window)}
	if r := s.Newest(); r != 0 {
		values = append(values, "newest", code.Label(string(r)))
	}
	if h, held := d.cfg.Progress.Held(d.course); held {
		values = append(values, "held_by", code.Label(string(h.Char)), "held_right", fmt.Sprintf("%d/%d", h.Right, h.Needs))
	}
	if d.keys == nil {
		return values
	}
	kind := d.keys.keying.Kind()
	values = append(values, "keyer", kind)
	hand := d.cfg.Progress.Profile()[kind]
	if hand == nil {
		return values
	}
	if hand.Dit > 0 {
		values = append(values, "dit", hand.Dit)
	}
	for _, part := range slices.Sorted(maps.Keys(hand.Rhythm)) {
		values = append(values, string(part), inDits(hand.Rhythm[part].Dits))
	}
	return values
}

// keyedValues returns how the last Send answer was read.
func (d *drillScreen) keyedValues() []any {
	if d.keyingItem() {
		k := d.keys.keyedItem
		return []any{"patterns", strings.Join(k.Patterns(), " "), "dit", k.Dit}
	}
	c, k := d.keys.char, d.keys.keyedChar
	values := []any{"pattern", c.Pattern, "dit", k.Dit}
	if d.keys.keying.Kind() != keyer.Straight {
		return values
	}
	var marks, gaps []string
	for _, m := range c.Marks {
		marks = append(marks, inDits(float64(m.Length)/float64(k.Dit)))
	}
	for _, g := range c.Gaps() {
		gaps = append(gaps, inDits(float64(g)/float64(k.Dit)))
	}
	return append(values, "marks", strings.Join(marks, " "), "gaps", strings.Join(gaps, " "))
}

// paddleValues returns when an iambic paddle's keys and elements came in the
// last answer, with the cause of a wrong one, and counts the answer.
func (d *drillScreen) paddleValues() []any {
	c := d.keys.keyed
	if c == nil {
		return nil
	}
	i := slices.IndexFunc(d.tallies, func(t *tally) bool { return t.char == d.result.Prompt.Label() })
	if i < 0 {
		i = len(d.tallies)
		d.tallies = append(d.tallies, &tally{char: d.result.Prompt.Label(), sent: map[string]int{}, causes: map[diag.Cause]int{}})
	}
	t := d.tallies[i]
	t.asked++
	values := characterValues(c, d.cfg.delay)
	if d.result.Correct {
		t.right++
		return values
	}
	cause := c.Judge(d.result.Prompt.Pattern, d.cfg.delay)
	t.causes[cause]++
	t.sent[patternLabel(d.keys.char.Pattern)]++
	return append(values, "cause", string(cause))
}

// noteKey records a press or release of the key for e. The caller defers it, so
// writing the file holds up neither the keyer nor the times it reads.
func (ks *keyState) noteKey(e keyer.Element, down bool) {
	ks.log.Record("key", "key", keyLabel(e), "down", down)
}

// noteStep records the step an iambic paddle's circuit rounds its times to, 0
// for none, once the session holds enough keying to tell.
func (ks *keyState) noteStep(log *diag.Log) {
	if ks.recorder == nil {
		return
	}
	if step, gaps, ok := ks.recorder.Step(); ok {
		log.Record("paddle", "step", step, "gaps", gaps)
	}
}

// take returns the recorder's record of c, or nil without one.
func (ks *keyState) take(c keyer.Char) *diag.Character {
	if ks.recorder == nil {
		return nil
	}
	taken, ok := ks.recorder.Take(c.Pattern)
	if !ok {
		return nil
	}
	return &taken
}

// noteChar records a character free keying read.
func (f *freeScreen) noteChar(c keyer.Char) {
	args := []any{"pattern", c.Pattern, "reads", patternLabel(c.Pattern), "word_start", c.WordStart, "dit", f.keys.keying.Timing().Dit}
	if t := f.keys.take(c); t != nil {
		args = append(args, characterValues(t, f.cfg.delay)...)
	}
	f.cfg.Log.Record("char", args...)
}

// tally counts what one character asked for came out as, and why.
type tally struct {
	char         string
	asked, right int
	sent         map[string]int
	causes       map[diag.Cause]int
}

func (t *tally) values() []any {
	var sent []string
	for _, label := range slices.SortedFunc(maps.Keys(t.sent), func(a, b string) int {
		return cmp.Or(cmp.Compare(t.sent[b], t.sent[a]), cmp.Compare(a, b))
	}) {
		sent = append(sent, fmt.Sprintf("%s %d", label, t.sent[label]))
	}
	values := []any{"char", t.char, "asked", t.asked, "right", t.right, "sent", strings.Join(sent, ", ")}
	for _, cause := range diag.Causes {
		values = append(values, string(cause), t.causes[cause])
	}
	return values
}

// characterValues returns c's times, from the first element as the learner
// heard it, delay after the keyer chose it, and what the other mode reads.
func characterValues(c *diag.Character, delay time.Duration) []any {
	starts := make([]string, len(c.Starts))
	for i, at := range c.Starts {
		starts[i] = strconv.FormatInt(at.Milliseconds(), 10)
	}
	values := []any{"starts", strings.Join(starts, " "), "off", c.Off, "delay", delay}
	for _, e := range []keyer.Element{keyer.Dit, keyer.Dah} {
		down, up, wentDown, letGo := c.Pressed(e)
		if wentDown {
			values = append(values, keyLabel(e)+"_down", down-delay)
		}
		if letGo {
			values = append(values, keyLabel(e)+"_up", up-delay)
		}
	}
	other, pattern := c.Other()
	return append(values, strings.ReplaceAll(string(other), "-", "_"), patternLabel(pattern))
}

// settingValues returns the names and values of the settings a log may show,
// which leaves out the callsigns and the key bindings.
func settingValues(s store.Settings) []any {
	return []any{
		"wpm", s.WPM, "fwpm", s.FWPM, "send_wpm", s.SendWPM, "flash_wpm", s.FlashWPM, "keyer", s.Keyer, "tone", s.Tone, "volume", s.Volume, "noise", s.Noise,
		"session", s.Session, "pause", s.Pause(), "answer_time", s.AnswerTime(), "colors", s.Colors, "free_keying", s.FreeKeying, "screen_reader", s.ScreenReader, "update_check", s.UpdateCheck,
	}
}

// terminalValues returns what the environment says about the terminal.
func terminalValues(getenv func(string) string) []any {
	program := getenv("TERM_PROGRAM")
	if getenv("WT_SESSION") != "" {
		program = cmp.Or(program, "Windows Terminal")
	}
	return []any{
		"term", getenv("TERM"), "program", program,
		"tmux", getenv("TMUX") != "", "ssh", getenv("SSH_CONNECTION") != "",
	}
}

// holdsCall reports whether text holds a callsign from s.
func holdsCall(text string, s store.Settings) bool {
	return s.Callsign != "" && strings.Contains(text, s.Callsign) ||
		slices.ContainsFunc(s.Contacts, func(call string) bool { return strings.Contains(text, call) })
}

// keyLabel names the key that keys e, which is 0 for the straight key.
func keyLabel(e keyer.Element) string {
	switch e {
	case keyer.Dit:
		return "dit"
	case keyer.Dah:
		return "dah"
	}
	return "straight"
}

func inDits(x float64) string { return strconv.FormatFloat(x, 'f', 2, 64) }
