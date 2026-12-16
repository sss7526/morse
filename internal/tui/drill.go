package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/timing"
)

const (
	// readyDelay gives the learner a moment before the first prompt.
	readyDelay = 800 * time.Millisecond
	// compareGap separates the replayed prompt from the replayed wrong answer.
	compareGap = 400 * time.Millisecond
	// wrongHold is how long a read drill shows a wrong answer's correction.
	wrongHold = 1500 * time.Millisecond
	// introRepeats is how many times listen mode plays a new character.
	introRepeats = 3
	// introHold is how long read modes show a new character.
	introHold = 2500 * time.Millisecond
	// enterGuard is how long Enter does nothing after feedback that waits for
	// it appears, so an Enter pressed to finish an item that just ended on
	// its own, or pressed twice to submit a copy, does not skip the feedback.
	enterGuard = 500 * time.Millisecond
)

type phase int

const (
	phaseReady phase = iota
	phasePrompt
	phaseIntro
	phaseFeedback
	phasePaused
)

// Messages carry the token current when their command started. Pausing,
// replaying and answering advance the token, so messages from abandoned
// commands arrive stale and change nothing.
type (
	nextMsg  struct{ token int }
	endedMsg struct{ token int }
	lampMsg  struct {
		token int
		lit   bool
	}
)

type drillScreen struct {
	cfg       *Config
	present   presentation
	material  drill.Material
	session   *drill.Session
	durations timing.Durations

	phase    phase
	paused   phase
	token    int
	prompt   drill.Prompt
	spans    []timing.Span
	sounding <-chan struct{}
	lit      bool
	result   *drill.Result
	status   string
	keys     *keyState // send drill only
	shown    time.Time // when feedback that waits for Enter appeared

	// Item copy only: the item playing, the answer typed so far, whether
	// the item has finished playing, and the scored item.
	sent   []code.Symbol
	typed  []rune
	played bool
	item   *drill.ItemResult
}

func newDrill(cfg *Config, present presentation, material drill.Material) (*drillScreen, error) {
	durations, err := cfg.Settings.Speed().Durations()
	if err != nil {
		return nil, err
	}
	course := drill.Course{Kind: present.kind(), Material: material}
	record := cfg.Progress.Record(course, koch.LCWO)
	d := &drillScreen{
		cfg:       cfg,
		present:   present,
		material:  material,
		durations: durations,
	}
	if material == drill.MyCalls {
		if d.session, err = drill.NewCallsSession(course.Kind, cfg.Settings.Calls(), record, koch.LCWO, cfg.Settings.Session, cfg.Rand); err != nil {
			return nil, err
		}
	} else {
		d.session = drill.NewSession(course, record, cfg.Settings.Session, cfg.Rand)
	}
	if material != drill.Characters {
		d.session.Know(cfg.Progress.Find(drill.Course{Kind: present.kind(), Material: drill.Characters}))
	}
	if present == presentSend {
		keying := cfg.Progress.Record(drill.Course{Kind: drill.Send, Material: drill.Characters}, koch.LCWO)
		if d.keys, err = newKeyState(cfg.keyer(), durations, keying, material.Sequence()); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func (d *drillScreen) init() tea.Cmd {
	d.token++
	ready := tick(readyDelay, nextMsg{d.token})
	if d.keys == nil || d.keys.paddle == nil || d.cfg.Sound == nil {
		return ready
	}
	d.cfg.Sound.SetKeyer(d.keys.paddle)
	return tea.Batch(ready, waitElement(d.keys.paddle))
}

// tick delivers msg after the given wait. Tests replace it to record what
// the drill schedules.
var tick = func(after time.Duration, msg tea.Msg) tea.Cmd {
	return tea.Tick(after, func(time.Time) tea.Msg { return msg })
}

// after waits for done to close, then for extra, then delivers msg. A nil
// done waits for extra alone.
func after(done <-chan struct{}, extra time.Duration, msg tea.Msg) tea.Cmd {
	if done == nil {
		return tick(extra, msg)
	}
	return func() tea.Msg {
		<-done
		time.Sleep(extra)
		return msg
	}
}

func (d *drillScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case nextMsg:
		if msg.token == d.token {
			return d.next()
		}
	case endedMsg:
		if msg.token == d.token && d.phase == phasePrompt {
			d.session.Expect(d.cfg.Now())
			d.played = true
		}
	case lampMsg:
		if msg.token == d.token {
			d.lit = msg.lit
		}
	case tea.KeyPressMsg:
		return d.key(msg)
	case tea.KeyReleaseMsg:
		if d.keys != nil {
			return d.keyUp(msg)
		}
	case elementMsg:
		if d.keys != nil {
			return d.element(msg)
		}
	case flushMsg:
		if d.keys != nil {
			return d.flush(msg)
		}
	case itemCheckMsg:
		if d.keys != nil && d.keys.reader != nil {
			return d.itemCheck(msg)
		}
	}
	return d, nil
}

func (d *drillScreen) key(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	if msg.IsRepeat {
		return d, nil
	}
	switch d.phase {
	case phasePaused:
		switch msg.String() {
		case "enter", "space":
			return d.resume()
		case "esc":
			return d.finish()
		}
		return d, nil
	case phaseReady, phaseIntro, phaseFeedback:
		switch {
		case msg.String() == "esc":
			return d.pause(), nil
		case msg.String() == "enter" && d.waitsForEnter() && d.cfg.Now().Sub(d.shown) >= enterGuard:
			if d.cfg.Sound != nil {
				d.cfg.Sound.Stop()
			}
			return d.next()
		}
		return d, nil
	}

	switch msg.String() {
	case "esc":
		return d.pause(), nil
	case "tab":
		if d.present != presentSend {
			return d, d.presentPrompt()
		}
	}
	if d.keys != nil {
		if d.keys.reader != nil && msg.String() == "enter" {
			return d.enterItem()
		}
		return d.keyDown(msg)
	}
	if d.material.Sequence() {
		return d.itemKey(msg)
	}
	text := answerText(msg)
	if text == "" {
		return d, nil
	}
	res, ok := d.session.Answer(text, d.cfg.Now())
	if !ok {
		return d, nil
	}
	d.result = &res
	d.phase = phaseFeedback
	d.save()
	return d, d.feedback(res)
}

func (d *drillScreen) next() (screen, tea.Cmd) {
	if d.material.Sequence() {
		return d.nextItem()
	}
	p, ok := d.session.Next()
	if !ok {
		return d.finish()
	}
	d.prompt = p
	d.result = nil
	d.spans = timing.Timeline([]code.Word{{p.Symbol}}, d.durations)
	if d.keys != nil {
		d.resetKeys()
	}
	if p.Intro {
		d.phase = phaseIntro
		return d, d.intro()
	}
	d.phase = phasePrompt
	return d, d.presentPrompt()
}

// presentPrompt starts or restarts the current prompt and sets its expected
// end.
func (d *drillScreen) presentPrompt() tea.Cmd {
	d.token++
	d.played = false
	now := d.cfg.Now()
	length := timing.Total(d.spans)
	switch d.present {
	case presentListen:
		d.cfg.Sound.Stop()
		d.sounding = d.cfg.Sound.Play(d.spans, 0)
		d.session.Expect(now.Add(length + d.cfg.Latency))
		return after(d.sounding, d.cfg.Latency, endedMsg{d.token})
	case presentFlash:
		d.session.Expect(now.Add(length))
		return d.flash()
	default:
		d.session.Expect(now)
		return nil
	}
}

// flash schedules the lamp edges of the current prompt.
func (d *drillScreen) flash() tea.Cmd {
	d.lit = false
	var cmds []tea.Cmd
	var at time.Duration
	for _, s := range d.spans {
		cmds = append(cmds, tick(at, lampMsg{d.token, s.Down}))
		at += s.Duration
	}
	cmds = append(cmds, tick(at, lampMsg{d.token, false}), tick(at, endedMsg{d.token}))
	return tea.Batch(cmds...)
}

func (d *drillScreen) intro() tea.Cmd {
	d.token++
	if d.present == presentSend && d.cfg.Sound != nil {
		d.cfg.Sound.Play(d.spans, 0)
	}
	if d.present != presentListen {
		return tick(introHold, nextMsg{d.token})
	}
	d.cfg.Sound.Stop()
	var done <-chan struct{}
	for i := range introRepeats {
		gap := time.Duration(0)
		if i > 0 {
			gap = compareGap
		}
		done = d.cfg.Sound.Play(d.spans, gap)
	}
	return after(done, d.cfg.Latency+d.cfg.Settings.Pause(), nextMsg{d.token})
}

func (d *drillScreen) feedback(res drill.Result) tea.Cmd {
	d.token++
	if d.present == presentSend {
		return d.sendFeedback(res.Correct)
	}
	if d.present != presentListen {
		hold := d.cfg.Settings.Pause()
		if !res.Correct {
			hold = wrongHold
		}
		return tick(hold, nextMsg{d.token})
	}
	done := d.sounding
	if !res.Correct {
		d.cfg.Sound.Play(d.spans, compareGap)
		answer := timing.Timeline([]code.Word{{res.Answer}}, d.durations)
		done = d.cfg.Sound.Play(answer, compareGap)
	}
	return after(done, d.cfg.Latency+d.cfg.Settings.Pause(), nextMsg{d.token})
}

func (d *drillScreen) pause() screen {
	d.token++
	if d.cfg.Sound != nil {
		d.cfg.Sound.Stop()
	}
	d.paused = d.phase
	d.phase = phasePaused
	d.lit = false
	d.typed = nil
	if d.keys != nil {
		d.resetKeys()
	}
	return d
}

func (d *drillScreen) resume() (screen, tea.Cmd) {
	switch d.paused {
	case phasePrompt:
		d.phase = phasePrompt
		return d, d.presentPrompt()
	case phaseIntro:
		d.phase = phaseIntro
		return d, d.intro()
	}
	d.token++
	d.phase = phaseReady
	return d, tick(readyDelay, nextMsg{d.token})
}

func (d *drillScreen) finish() (screen, tea.Cmd) {
	d.token++
	if d.cfg.Sound != nil {
		d.cfg.Sound.Stop()
	}
	if d.keys != nil {
		d.closeKeys()
	}
	d.save()
	return newResults(d.cfg, d.session.Summary(), d.present, d.material, d.status), nil
}

func (d *drillScreen) save() {
	if d.cfg.Save == nil {
		return
	}
	if err := d.cfg.Save(d.cfg.Progress); err != nil {
		d.status = "progress not saved: " + err.Error()
	}
}

func (d *drillScreen) view() string {
	course := d.session.Course()
	right, answered := d.session.Score()
	name := title(d.present, d.material)
	counted := "answers"
	if noun := d.material.Noun(); noun != "" {
		counted = noun + "s"
	}
	level := fmt.Sprintf("level %2d of %d   ", course.Level, len([]rune(course.Order)))
	if d.material == drill.MyCalls {
		level = ""
	}
	header := fmt.Sprintf("%-6s   %s%s %3d/%d   correct %4s",
		name, level, counted, answered, d.session.Length(), drill.Percent(right, answered))
	header = titleStyle.Render(header[:len(name)]) + header[len(name):]

	rows := []string{header, "", panelStyle.Render(d.panel()), "", d.grid(course)}
	if d.status != "" {
		rows = append(rows, badStyle.Render(d.status))
	}
	rows = append(rows, "", dimStyle.Render(d.help()))
	return lipgloss.JoinVertical(lipgloss.Center, rows...)
}

func (d *drillScreen) panel() string {
	switch d.phase {
	case phaseReady:
		return "Get ready"
	case phasePaused:
		return "Paused"
	case phaseIntro:
		lines := []string{dimStyle.Render("New character"), "", goodStyle.Render(d.prompt.Symbol.Label())}
		if d.present != presentListen {
			lines = append(lines, "", bars(d.spans, d.durations))
		}
		return strings.Join(lines, "\n")
	case phaseFeedback:
		switch {
		case d.material.Sequence():
			return d.itemPanel()
		case d.present == presentSend:
			return d.sendPanel()
		}
		return d.feedbackPanel()
	}
	if d.material.Sequence() {
		if d.keys != nil {
			return d.keyingPanel()
		}
		return d.typingPanel()
	}
	switch d.present {
	case presentSend:
		return keyStyle.Render(d.prompt.Symbol.Label()) + "\n\n" + dimStyle.Render("key the character shown")
	case presentListen:
		return "?\n\n" + dimStyle.Render("press the character you hear")
	case presentFlash:
		return lamp(d.lit)
	default:
		return bars(d.spans, d.durations) + "\n\n" + dimStyle.Render("press the character shown")
	}
}

func (d *drillScreen) feedbackPanel() string {
	res := d.result
	if res.Correct {
		when := fmt.Sprintf("%.2f s", res.Response.Seconds())
		if res.Response < 0 {
			when = "before the end"
		}
		lines := []string{goodStyle.Render(res.Prompt.Label()), "", dimStyle.Render("correct, " + when)}
		if d.present != presentListen {
			lines = append(lines, "", bars(d.spans, d.durations))
		}
		if res.Unlocked != 0 {
			lines = append(lines, "", goodStyle.Render("Unlocked "+labels([]rune{res.Unlocked})))
		}
		return strings.Join(lines, "\n")
	}
	lines := []string{badStyle.Render(res.Prompt.Label())}
	if d.present == presentListen {
		return strings.Join(append(lines, "", dimStyle.Render("you pressed "+res.Answer.Label())), "\n")
	}
	answer := timing.Timeline([]code.Word{{res.Answer}}, d.durations)
	rows := strip([][]timing.Span{d.spans, answer}, d.durations.Dit, panelInner)
	lines = append(lines, "", rows[0], "", dimStyle.Render("you pressed "+res.Answer.Label()), "", dimStyle.Render(rows[1]))
	return strings.Join(lines, "\n")
}

// gridWidth is the most columns a row of the grid takes, inside an
// 80-column terminal.
const gridWidth = 78

// grid shows the unlocked characters and lights the one just answered, by
// its pattern, so + lights AR.
func (d *drillScreen) grid(course koch.Progress) string {
	var rows, cells []string
	width := 0
	for _, r := range course.Characters() {
		sym, _ := code.Character(r)
		style := cellStyle
		if d.phase == phaseFeedback && d.result != nil && d.result.Answer.Pattern == sym.Pattern {
			style = litCellStyle
		}
		cell := style.Render(sym.Label())
		if width+lipgloss.Width(cell) > gridWidth {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
			cells, width = nil, 0
		}
		cells = append(cells, cell)
		width += lipgloss.Width(cell)
	}
	rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// waitsForEnter reports whether the feedback on screen stays up until Enter:
// a Send item's does, and a Listen callsign's, generated or from the
// learner's list.
func (d *drillScreen) waitsForEnter() bool {
	if d.phase != phaseFeedback {
		return false
	}
	sendItem := d.keys != nil && d.keys.reader != nil
	callsign := d.material == drill.Callsigns || d.material == drill.MyCalls
	return sendItem || d.present == presentListen && callsign
}

func (d *drillScreen) help() string {
	switch d.phase {
	case phasePaused:
		return "Enter resume   Esc end session"
	case phaseFeedback:
		if d.waitsForEnter() {
			return "Enter next   Esc pause"
		}
		return "Esc pause"
	case phasePrompt:
		if d.material.Sequence() {
			if d.keys != nil {
				return d.keyHelp() + "   Enter done   Esc pause"
			}
			return "Enter submit   Backspace delete   Tab replay   Esc pause"
		}
		switch d.present {
		case presentPattern:
			return "Esc pause"
		case presentSend:
			return d.keyHelp() + "   Esc pause"
		}
		return "Tab replay   Esc pause"
	default:
		return "Esc pause"
	}
}
