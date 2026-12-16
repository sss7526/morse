package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// sendHold is how long the send drill shows a correct answer's timing.
const sendHold = time.Second

type (
	// elementMsg reports an element a paddle keyer started. It names its
	// paddle, so an element from a finished drill's keyer changes nothing.
	elementMsg struct {
		paddle keyer.Paddle
		e      keyer.Element
	}
	flushMsg struct{ token int }
)

// keyState is the send drill's keying: the keyer, the decoder reading it,
// the keys held down, the keyer's learned rhythm, and the Send character
// record that keeps the straight key's dit and each keyer's rhythm between
// sessions.
type keyState struct {
	kind    keyer.Kind
	paddle  keyer.Paddle // nil for a straight key
	decoder *keyer.Decoder
	// down holds the bindings currently held, so a repeated press without a
	// release in between counts once. It stays empty on terminals that send
	// no releases.
	down   map[string]bool
	first  time.Time // the current prompt's first key press
	char   keyer.Char
	rhythm keyer.Rhythm
	record *drill.Record
}

// newKeyState starts a straight key's decoder from the dit length record
// saved from earlier sessions, or from the set speed when it has none. The
// decoder ends characters where the keyer's rhythm in record ends them, or
// the textbook rhythm when record has none for the keyer.
func newKeyState(kind keyer.Kind, d timing.Durations, record *drill.Record) (*keyState, error) {
	ks := &keyState{kind: kind, down: map[string]bool{}, record: record, rhythm: keyer.Textbook()}
	if r, ok := record.Rhythms[kind]; ok {
		ks.rhythm = r
	}
	if ks.kind == keyer.Straight {
		dit := d.Dit
		if record.StraightDit > 0 {
			dit = record.StraightDit
		}
		ks.decoder = keyer.NewDecoder(dit, keyer.CharGap, true)
		ks.setCharGaps()
		return ks, nil
	}
	paddle, err := keyer.NewPaddle(ks.kind, d)
	if err != nil {
		return nil, err
	}
	ks.paddle = paddle
	ks.decoder = keyer.NewDecoder(d.Dit, keyer.CharGap, false)
	ks.setCharGaps()
	return ks, nil
}

func (ks *keyState) setCharGaps() {
	ks.decoder.SetCharGaps(ks.rhythm.CharEnd(keyer.Dit), ks.rhythm.CharEnd(keyer.Dah))
}

// learn teaches the rhythm from marks keyed for target, and keeps it on the
// record when it learned.
func (ks *keyState) learn(k keyer.Keyed, target []string) bool {
	if !ks.rhythm.Learn(k, target) {
		return false
	}
	if ks.record.Rhythms == nil {
		ks.record.Rhythms = map[keyer.Kind]keyer.Rhythm{}
	}
	ks.record.Rhythms[ks.kind] = ks.rhythm
	return true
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

// binding returns the paddle element or straight key that name is bound to
// in the active keyer.
func (d *drillScreen) binding(name string) (e keyer.Element, straight, ok bool) {
	s := d.cfg.Settings
	if d.keys.kind == keyer.Straight {
		return 0, true, name == s.StraightKey
	}
	switch name {
	case s.DitKey:
		return keyer.Dit, false, true
	case s.DahKey:
		return keyer.Dah, false, true
	}
	return 0, false, false
}

func (d *drillScreen) keyDown(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	ks := d.keys
	name := msg.String()
	e, straight, ok := d.binding(name)
	if !ok {
		return d, nil
	}
	if d.cfg.Releases {
		if ks.down[name] {
			return d, nil
		}
		ks.down[name] = true
	}
	now := d.cfg.Now()
	if ks.first.IsZero() {
		ks.first = now
	}
	if !straight {
		ks.paddle.Press(e)
		return d, nil
	}
	if c, ok := ks.decoder.Down(now); ok {
		return d.keyed(c)
	}
	if d.cfg.Sound != nil {
		d.cfg.Sound.SetKey(true)
	}
	return d, nil
}

// keyUp handles a release in any phase, so a key held across a phase change
// still lets go of the sidetone and the paddle.
func (d *drillScreen) keyUp(msg tea.KeyReleaseMsg) (screen, tea.Cmd) {
	ks := d.keys
	name := msg.String()
	delete(ks.down, name)
	e, straight, ok := d.binding(name)
	if !ok {
		return d, nil
	}
	if !straight {
		ks.paddle.Release(e)
		return d, nil
	}
	if d.cfg.Sound != nil {
		d.cfg.Sound.SetKey(false)
	}
	if d.phase != phasePrompt {
		return d, nil
	}
	ks.decoder.Up(d.cfg.Now())
	return d, d.flushAt()
}

func (d *drillScreen) element(msg elementMsg) (screen, tea.Cmd) {
	ks := d.keys
	if msg.paddle != ks.paddle {
		return d, nil
	}
	wait := waitElement(ks.paddle)
	if d.phase != phasePrompt {
		return d, wait
	}
	now := d.cfg.Now()
	if c, ok := ks.decoder.Down(now); ok {
		s, cmd := d.keyed(c)
		return s, tea.Batch(wait, cmd)
	}
	mark := d.durations.Dit
	if msg.e == keyer.Dah {
		mark = d.durations.Dah
	}
	ks.decoder.Up(now.Add(mark))
	return d, tea.Batch(wait, d.flushAt())
}

// flushAt schedules a flushMsg for when the character being keyed would end.
func (d *drillScreen) flushAt() tea.Cmd {
	end, ok := d.keys.decoder.Deadline()
	if !ok {
		return nil
	}
	return tick(end.Sub(d.cfg.Now()), flushMsg{d.token})
}

func (d *drillScreen) flush(msg flushMsg) (screen, tea.Cmd) {
	if msg.token != d.token || d.phase != phasePrompt {
		return d, nil
	}
	if c, ok := d.keys.decoder.Flush(d.cfg.Now()); ok {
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
	if ks.learn(keyer.Read(c.Marks, c.Dit, ks.rhythm), []string{res.Prompt.Pattern}) {
		ks.setCharGaps()
	}
	if ks.paddle != nil {
		ks.paddle.Reset()
	} else {
		ks.record.StraightDit = ks.decoder.Dit()
	}
	d.result = &res
	d.phase = phaseFeedback
	d.save()
	return d, d.feedback(res)
}

// resetKeys clears the keying state for a new prompt or a pause.
func (d *drillScreen) resetKeys() {
	ks := d.keys
	ks.first = time.Time{}
	ks.decoder.Reset()
	if ks.paddle != nil {
		ks.paddle.Reset()
	}
	if d.cfg.Sound != nil {
		d.cfg.Sound.SetKey(false)
	}
}

func (d *drillScreen) closeKeys() {
	ks := d.keys
	if d.cfg.Sound != nil {
		d.cfg.Sound.SetKey(false)
		if ks.paddle != nil {
			d.cfg.Sound.SetKeyer(nil)
		}
	}
	if ks.paddle != nil {
		ks.paddle.Close()
	}
}

func (d *drillScreen) sendFeedback(correct bool) tea.Cmd {
	if correct {
		return tick(sendHold, nextMsg{d.token})
	}
	if d.cfg.Sound == nil {
		return tick(wrongHold, nextMsg{d.token})
	}
	done := d.cfg.Sound.Play(d.spans, compareGap)
	return after(done, d.cfg.Latency+d.cfg.Settings.Pause(), nextMsg{d.token})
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
		style.Render(res.Prompt.Text),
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
		lines = append(lines, dimStyle.Render("you sent "+res.Answer.Text))
	}
	if d.keys.kind == keyer.Straight {
		for _, l := range keyedTiming(c) {
			lines = append(lines, dimStyle.Render(l))
		}
	}
	if res.Unlocked != 0 {
		lines = append(lines, goodStyle.Render(fmt.Sprintf("Unlocked %c", res.Unlocked)))
	}
	return strings.Join(lines, "\n")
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

// keyedTiming summarizes a straight key character against its own dit: the
// speed it implies and the dah to dit ratio on one line, and each gap in dits
// on the next.
func keyedTiming(c keyer.Char) []string {
	dit := c.MeanDit()
	if dit == 0 {
		dit = c.MeanDah() / 3
	}
	if dit <= 0 {
		return nil
	}
	speed := fmt.Sprintf("%.0f WPM", 1.2/dit.Seconds())
	if c.MeanDit() > 0 && c.MeanDah() > 0 {
		speed += fmt.Sprintf("   dah/dit %.1f", float64(c.MeanDah())/float64(c.MeanDit()))
	}
	lines := []string{speed}
	if gaps := c.Gaps(); len(gaps) > 0 {
		units := make([]string, len(gaps))
		for i, g := range gaps {
			units[i] = fmt.Sprintf("%.1f", float64(g)/float64(dit))
		}
		lines = append(lines, "gaps "+strings.Join(units, " ")+" dits")
	}
	return lines
}

func (d *drillScreen) keyHelp() string {
	s := d.cfg.Settings
	if d.keys.kind == keyer.Straight {
		return keyName(s.StraightKey) + " key"
	}
	return fmt.Sprintf("%s dit   %s dah", keyName(s.DitKey), keyName(s.DahKey))
}
