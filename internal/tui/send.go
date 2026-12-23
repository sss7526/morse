package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// sendHold is how long Send characters shows a correct answer's timing.
const sendHold = time.Second

type (
	// elementMsg reports an element a paddle keyer started. It names its
	// paddle, so an element from a finished drill's keyer changes nothing.
	elementMsg struct {
		paddle keyer.Paddle
		e      keyer.Element
	}
	flushMsg struct{ token int }
	// itemCheckMsg asks whether a Send item has ended on its own: marks is
	// how many marks the item held when the check was scheduled.
	itemCheckMsg struct{ token, marks int }
)

// keyState is a screen's keying as the screen sees it: the keys it
// binds and holds, and what it draws. keying reads the timing and learns
// from it.
type keyState struct {
	keying   *keyer.Keying
	bindings keyerKeys
	// down holds each key held, by its code, and the element it keys. A
	// repeated press without a release in between counts once, and a release
	// finds its press whatever modifiers have changed since, which change the
	// key's name. It stays empty on terminals that send no releases.
	down  map[rune]keyer.Element
	first time.Time // the current prompt's first key press
	char  keyer.Char
	// keyedChar is char as LearnChar read it, for its timing line.
	keyedChar keyer.Keyed
	// keyedItem is the last Send item submitted, for its timing line.
	keyedItem keyer.Keyed
	// log receives each press and release. It is nil while there is no log, and
	// while the prompt holds a callsign.
	log *diag.Log
	// recorder stands in for an iambic paddle while there is a log, and keyed is
	// its record of the last character of a Send session, where it has one.
	recorder *diag.Paddle
	keyed    *diag.Character
}

// newKeyState starts the keying of a Send session on s's keyer, learning into
// profile.
func newKeyState(s store.Settings, d timing.Durations, profile keyer.Profile, reading keyer.Reading) (*keyState, error) {
	keying, err := keyer.NewKeying(s.Keyer, d, profile, reading)
	if err != nil {
		return nil, err
	}
	return &keyState{keying: keying, bindings: newKeyerKeys(s), down: map[rune]keyer.Element{}}, nil
}

// record has log receive the keys, and records what an iambic paddle does.
func (ks *keyState) record(cfg *Config, d timing.Durations) {
	ks.log = cfg.Log
	if kind := ks.keying.Kind(); cfg.Log != nil && (kind == keyer.IambicA || kind == keyer.IambicB) {
		ks.recorder = diag.NewPaddle(ks.keying.Paddle(), kind, d, cfg.Now)
	}
}

// paddle returns the paddle the keys and the synthesizer drive, or nil for a
// straight key.
func (ks *keyState) paddle() keyer.Paddle {
	if ks.recorder != nil {
		return ks.recorder
	}
	return ks.keying.Paddle()
}

// attach has the synthesizer send the paddle's elements and returns the command
// that delivers the first. A straight key, or a paddle with no sound, needs
// neither.
func (ks *keyState) attach(cfg *Config) tea.Cmd {
	paddle := ks.paddle()
	if paddle == nil || cfg.Sound == nil {
		return nil
	}
	cfg.Sound.SetKeyer(paddle)
	return waitElement(paddle)
}

// hold records a press of a keyer key at now and returns the element it keys,
// or 0 for the straight key. ok is false for a key bound to neither, and where
// the terminal sends releases, for a key already held.
func (ks *keyState) hold(msg tea.KeyPressMsg, releases bool, now time.Time) (e keyer.Element, ok bool) {
	e, ok = ks.element(msg)
	if !ok {
		ks.log.Record("key", "key", "other", "down", true)
		return 0, false
	}
	if releases {
		if _, held := ks.down[msg.Code]; held {
			return 0, false
		}
		ks.down[msg.Code] = e
	}
	ks.log.Record("key", "key", keyLabel(e), "down", true)
	if ks.first.IsZero() {
		ks.first = now
	}
	return e, true
}

// letGo records a release and returns the element its press keyed. ok is false
// for a release whose press down lacks: only the tap paddle keys without
// releases, and it ignores them.
func (ks *keyState) letGo(msg tea.KeyReleaseMsg) (e keyer.Element, ok bool) {
	e, ok = ks.down[msg.Code]
	delete(ks.down, msg.Code)
	if ok {
		ks.log.Record("key", "key", keyLabel(e), "down", false)
	}
	return e, ok
}

// reset clears what was keyed, for a new prompt or a pause.
func (ks *keyState) reset(sound Sounder) {
	ks.first = time.Time{}
	ks.keying.Reset()
	ks.resetPaddle()
	sound.SetKey(false)
}

// detach ends the sidetone and closes the paddle.
func (ks *keyState) detach(sound Sounder) {
	sound.SetKey(false)
	if p := ks.paddle(); p != nil {
		sound.SetKeyer(nil)
		p.Close()
	}
}

// resetPaddle drops the elements a paddle still holds once an answer is in.
func (ks *keyState) resetPaddle() {
	if p := ks.paddle(); p != nil {
		p.Reset()
	}
}

// element returns the element msg's key sends on the active paddle, or 0 for
// the straight key. ok is false for a key bound to neither.
func (ks *keyState) element(msg fmt.Stringer) (e keyer.Element, ok bool) {
	switch {
	case key.Matches(msg, ks.bindings.straight):
		return 0, true
	case key.Matches(msg, ks.bindings.dit):
		return keyer.Dit, true
	case key.Matches(msg, ks.bindings.dah):
		return keyer.Dah, true
	}
	return 0, false
}

func (d *drillScreen) keyDown(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	ks := d.keys
	now := d.cfg.Now()
	e, ok := ks.hold(msg, d.cfg.releases, now)
	if !ok {
		return d, nil
	}
	if e != 0 {
		ks.paddle().Press(e)
		return d, nil
	}
	if c, ok := ks.keying.Down(now); ok {
		return d.keyed(c)
	}
	d.cfg.sound().SetKey(true)
	return d, nil
}

// keyUp handles a release in any phase, so a key held across a phase change
// still lets go of the sidetone and the paddle.
func (d *drillScreen) keyUp(msg tea.KeyReleaseMsg) (screen, tea.Cmd) {
	ks := d.keys
	e, ok := ks.letGo(msg)
	if !ok {
		return d, nil
	}
	if e != 0 {
		ks.paddle().Release(e)
		// A check that came while the paddle was held submitted nothing;
		// the release checks again.
		if d.keyingItem() && d.phase == phasePrompt && len(ks.down) == 0 {
			return d, d.checkItem()
		}
		return d, nil
	}
	d.cfg.sound().SetKey(false)
	if d.phase != phasePrompt {
		return d, nil
	}
	ks.keying.Up(d.cfg.Now())
	if d.keyingItem() {
		return d, d.checkItem()
	}
	return d, d.flushAt()
}

func (d *drillScreen) element(msg elementMsg) (screen, tea.Cmd) {
	ks := d.keys
	if msg.paddle != ks.paddle() {
		return d, nil
	}
	wait := waitElement(msg.paddle)
	if d.phase != phasePrompt {
		return d, wait
	}
	ks.log.Record("element", "sends", keyLabel(msg.e))
	if c, ok := ks.keying.Element(msg.e, d.cfg.Now()); ok {
		s, cmd := d.keyed(c)
		return s, tea.Batch(wait, cmd)
	}
	if d.keyingItem() {
		return d, tea.Batch(wait, d.checkItem())
	}
	return d, tea.Batch(wait, d.flushAt())
}

// checkItem schedules an itemCheckMsg for when the item's last character
// would end.
func (d *drillScreen) checkItem() tea.Cmd {
	keying := d.keys.keying
	end, ok := keying.Deadline()
	if !ok {
		return nil
	}
	return tick(end.Sub(d.cfg.Now()), itemCheckMsg{d.token, keying.MarkCount()})
}

// itemCheck submits the item when it already reads as the item shown, no
// key is down, and nothing was keyed since the check was scheduled. A
// missed item waits for Enter. A straight key falls back to the tap paddle
// on a terminal that sends no releases, so down holds the key whenever the
// reader holds a mark open, and each release schedules a check of its own.
func (d *drillScreen) itemCheck(msg itemCheckMsg) (screen, tea.Cmd) {
	ks := d.keys
	if msg.token != d.token || d.phase != phasePrompt || len(ks.down) > 0 || ks.keying.MarkCount() != msg.marks {
		return d, nil
	}
	k := ks.keying.Item()
	if !slices.Equal(d.session.KeyedText(k.Patterns()), d.prompt.Word().Runes()) {
		return d, nil
	}
	return d.submitKeyed(k)
}

// enterItem submits the item keyed so far, leaving out a mark still held.
func (d *drillScreen) enterItem() (screen, tea.Cmd) {
	if d.keys.keying.MarkCount() == 0 {
		return d, nil
	}
	return d.submitKeyed(d.keys.keying.Item())
}

// submitKeyed scores the keyed item and teaches the rhythm from it. The
// feedback stays up until Enter.
func (d *drillScreen) submitKeyed(k keyer.Keyed) (screen, tea.Cmd) {
	ks := d.keys
	g, ok := d.session.AnswerKeyed(k.Patterns())
	if !ok {
		return d, nil
	}
	ks.keying.LearnItem(k, d.prompt.Words)
	ks.keyedItem = k
	ks.resetPaddle()
	d.cfg.sound().SetKey(false)
	return d, d.showItem(g)
}

// flushAt schedules a flushMsg for when the character being keyed would end.
func (d *drillScreen) flushAt() tea.Cmd {
	end, ok := d.keys.keying.Deadline()
	if !ok {
		return nil
	}
	return tick(end.Sub(d.cfg.Now()), flushMsg{d.token})
}

func (d *drillScreen) flush(msg flushMsg) (screen, tea.Cmd) {
	if msg.token != d.token || d.phase != phasePrompt {
		return d, nil
	}
	if c, ok := d.keys.keying.Flush(d.cfg.Now()); ok {
		return d.keyed(c)
	}
	return d, nil
}

func (d *drillScreen) keyed(c keyer.Char) (screen, tea.Cmd) {
	ks := d.keys
	res, ok := d.session.AnswerPattern(c.Pattern, ks.first)
	if !ok {
		return d, nil
	}
	ks.char = c
	ks.keyedChar = ks.keying.LearnChar(c, res.Prompt.Pattern)
	ks.keyed = ks.take(c)
	ks.resetPaddle()
	return d.scored(res, true)
}

func (d *drillScreen) sendPanel() string {
	res := d.result
	c := d.keys.char
	sent := charSpans(c)
	rows := strip([][]timing.Span{d.spans, sent}, d.durations.Dit, panelWidth-12)
	style := goodStyle
	if !res.Correct {
		style = badStyle
	}
	lines := []string{
		d.promptLine(style),
		"",
		dimStyle.Render("code  " + rows[0]),
		dimStyle.Render("sent  ") + rows[1],
		"",
	}
	switch {
	case res.Correct:
		lines = append(lines, dimStyle.Render(fmt.Sprintf("correct, %.2f s", res.Response.Seconds())))
	case res.Answer.Text == "":
		lines = append(lines, dimStyle.Render("you sent "+res.Answer.Pattern+", no character"))
	default:
		lines = append(lines, dimStyle.Render("you sent "+res.Answer.Label()))
	}
	if d.keys.keying.Kind() == keyer.Straight {
		for _, l := range keyedTiming(d.keys.keyedChar, c) {
			lines = append(lines, dimStyle.Render(l))
		}
	}
	if res.Unlocked != 0 {
		lines = append(lines, unlockedLine([]rune{res.Unlocked}))
	}
	return strings.Join(lines, "\n")
}

// waitElement delivers the paddle's next element, and nothing once the
// paddle closes.
func waitElement(p keyer.Paddle) tea.Cmd {
	return func() tea.Msg {
		e, ok := <-p.Sent()
		if !ok {
			return nil
		}
		return elementMsg{p, e}
	}
}

// charSpans returns a keyed character's marks and the gaps between them.
func charSpans(c keyer.Char) []timing.Span {
	var spans []timing.Span
	gaps := c.Gaps()
	for i, m := range c.Marks {
		if i > 0 {
			spans = append(spans, timing.Span{Duration: gaps[i-1]})
		}
		spans = append(spans, timing.Span{Down: true, Duration: m.Length})
	}
	return spans
}

// keyedTiming summarizes a straight key character c against k, its marks
// as the keying read them: speedLine on one line, and each gap in k's dits
// on the next.
func keyedTiming(k keyer.Keyed, c keyer.Char) []string {
	lines := []string{speedLine(k)}
	if gaps := c.Gaps(); len(gaps) > 0 {
		units := make([]string, len(gaps))
		for i, g := range gaps {
			units[i] = fmt.Sprintf("%.1f", float64(g)/float64(k.Dit))
		}
		lines = append(lines, "gaps "+strings.Join(units, " ")+" dits")
	}
	return lines
}
