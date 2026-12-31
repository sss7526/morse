package tui

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dustin/go-humanize/english"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

const (
	// readyDelay gives the learner a moment before the first prompt.
	readyDelay = 800 * time.Millisecond
	// compareGap separates the replayed prompt from the replayed wrong answer,
	// and is how long the lamp shows dark before it sends.
	compareGap = 400 * time.Millisecond
	// wrongHold is how long Read shows a wrong answer's correction, and the
	// least time Flash does.
	wrongHold = 1500 * time.Millisecond
	// introRepeats is how many times Listen plays a new character.
	introRepeats = 3
	// introHold is the least time a new character shows in Read and Send.
	introHold = 2500 * time.Millisecond
	// enterGuard is how long Enter does nothing after feedback that waits for
	// it appears, so an Enter pressed to finish an item that just ended on
	// its own, or pressed twice to submit a copy, does not skip the feedback.
	enterGuard = 500 * time.Millisecond
)

// soundSlack is how long past the expected end of its sound a wait gives up
// on an output that stopped before it played the sound out.
const soundSlack = time.Second

// gridWidth is the most columns a row of the grid takes, inside an
// 80-column terminal.
const gridWidth = 78

// tick delivers msg after the given wait. Tests replace it to record what
// the drill schedules.
var tick = func(after time.Duration, msg tea.Msg) tea.Cmd {
	return tea.Tick(after, func(time.Time) tea.Msg { return msg })
}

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
	// lateMsg ends the time to answer.
	lateMsg struct{ token int }
	lampMsg struct {
		token int
		lit   bool
	}
)

type drillScreen struct {
	cfg     *Config
	course  drill.Course
	session *drill.Session
	// sitting groups the answers the store saves.
	sitting   *store.Sitting
	durations timing.Durations

	phase  phase
	paused phase
	token  int
	prompt drill.Prompt
	// played reports whether the prompt has played through since it came up or
	// a pause ended. The response time runs from the end of that first play.
	played   bool
	spans    []timing.Span
	sounding <-chan struct{}
	lit      bool
	result   *drill.Result
	// missed says how the prompt ended when it got no answer, or is empty.
	missed string
	status string
	told   string    // the status a spoken line gave last
	keys   *keyState // send drill only
	shown  time.Time // when feedback that Enter ends appeared
	// held reports that a spoken line announced the first prompt or a new
	// character, and Enter starts it.
	held bool

	// prompts counts the prompts for the log. lampDue holds when each lamp edge
	// still to come is due, and lampLate how late the latest came.
	prompts  int
	lampDue  []time.Time
	lampLate time.Duration
	// tallies counts, for the log, what each character keyed on an iambic
	// paddle came out as.
	tallies []*tally

	// A prosign answer in Listen or Flash: the letters of a name typed so far, and when
	// the first was pressed.
	entry   string
	entryAt time.Time

	// Item copy only: the answer typed so far, and the scored item.
	typed []rune
	item  *drill.ItemResult
}

func newDrill(cfg *Config, course drill.Course) (*drillScreen, error) {
	durations, err := cfg.Settings.SpeedFor(course.Skill).Durations()
	if err != nil {
		return nil, err
	}
	settings := cfg.Settings
	settings.Keyer = cfg.keyer()
	session, sitting, err := cfg.Progress.Start(course, settings, cfg.Now(), cfg.Rand)
	if err != nil {
		return nil, err
	}
	d := &drillScreen{
		cfg:       cfg,
		course:    course,
		durations: durations,
		session:   session,
		sitting:   sitting,
	}
	if course.Skill == drill.Send {
		reading := keyer.ReadChars
		if course.Material.Sequence() {
			reading = keyer.ReadItems
		}
		if d.keys, err = newKeyState(settings, durations, cfg.Progress.Profile(), reading); err != nil {
			return nil, err
		}
		d.keys.record(cfg, durations)
	}
	if course.Skill == drill.Send && cfg.speaks() {
		session.Untimed()
	}
	d.noteSession()
	return d, nil
}

func (d *drillScreen) init() tea.Cmd {
	d.token++
	var ready tea.Cmd
	if d.cfg.speaks() {
		d.sayStart()
	} else {
		d.setNoise(d.cfg.Settings.Noise)
		ready = tick(readyDelay, nextMsg{d.token})
	}
	if d.keys == nil {
		return ready
	}
	return tea.Batch(ready, d.keys.attach(d.cfg))
}

// setNoise plays the hiss of a Listen session at level, or ends it at 0. The hiss
// goes on through a session. In one that speaks, it plays only from the wait for
// the key's name to the end of the Morse.
func (d *drillScreen) setNoise(level float64) {
	if d.course.Skill != drill.Listen {
		return
	}
	if err := d.cfg.sound().SetNoise(level); err != nil {
		d.status = err.Error()
	}
}

func (d *drillScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	if d.lostSound() {
		return d.finish()
	}
	switch msg := msg.(type) {
	case nextMsg:
		if msg.token == d.token {
			return d.next()
		}
	case endedMsg:
		if msg.token == d.token && d.phase == phasePrompt {
			d.expect(d.cfg.Now())
			d.played = true
			if d.cfg.speaks() {
				d.setNoise(0)
			}
			if limit := d.cfg.answerTime(d.course); limit > 0 {
				return d, tick(limit, lateMsg{d.token})
			}
		}
	case lateMsg:
		if msg.token == d.token && d.phase == phasePrompt {
			return d.miss("too late")
		}
	case lampMsg:
		if msg.token == d.token {
			d.lit = msg.lit
			d.noteLamp()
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
		if d.keyingItem() {
			return d.itemCheck(msg)
		}
	}
	return d, nil
}

func (d *drillScreen) key(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	if msg.IsRepeat {
		return d, nil
	}
	k := d.bindings()
	switch {
	case key.Matches(msg, k.start):
		d.held = false
		if d.phase == phaseReady {
			return d.next()
		}
		return d, d.playIntro()
	case key.Matches(msg, k.resume):
		return d.resume()
	case key.Matches(msg, k.end):
		return d.finish()
	case key.Matches(msg, k.pause):
		return d.pause(), nil
	case key.Matches(msg, k.next):
		// Spoken feedback on a character needs no guard: Enter never ends its
		// answer.
		if (d.item != nil || !d.cfg.speaks()) && d.cfg.Now().Sub(d.shown) < enterGuard {
			return d, nil
		}
		d.cfg.sound().Stop()
		return d.next()
	case key.Matches(msg, k.replay) && d.phase == phaseFeedback:
		d.cfg.sound().Stop()
		if d.item != nil {
			d.playAgain()
		} else {
			d.compare(*d.result)
		}
		return d, nil
	case key.Matches(msg, k.replay):
		d.cfg.Log.Record("replay")
		d.entry = ""
		return d, d.presentPrompt()
	case key.Matches(msg, k.giveUp):
		return d.miss("gave up")
	case key.Matches(msg, k.done):
		return d.enterItem()
	}
	if d.phase != phasePrompt {
		return d, nil
	}
	if d.keys != nil {
		return d.keyDown(msg)
	}
	if d.course.Material.Sequence() {
		return d.itemKey(msg)
	}
	if d.course.Material == drill.Prosigns {
		return d.entryKey(msg)
	}
	text := answerText(msg)
	if text == "" {
		return d, nil
	}
	return d.answer(text, d.cfg.Now())
}

// entryKey takes a key of a prosign answer in Listen or Flash. A letter that
// continues a prosign's name joins the letters typed so far, and the answer
// goes in once they spell a whole name; no name begins another. Any other key
// with a Morse pattern ends the answer: alone as that character, scored by its
// pattern, or after letters as everything typed. Backspace removes the last
// letter.
func (d *drillScreen) entryKey(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	if key.Matches(msg, d.bindings().erase) {
		if n := len(d.entry); n > 0 {
			d.sayErased(rune(d.entry[n-1]))
			d.entry = d.entry[:n-1]
		}
		return d, nil
	}
	r, ok := morseRune(msg)
	if !ok {
		return d, nil
	}
	if d.entry == "" {
		d.entryAt = d.cfg.Now()
	}
	letters := d.entry + string(r)
	d.entry = ""
	switch {
	case slices.ContainsFunc(code.ProsignNames(), func(name string) bool {
		return name != letters && strings.HasPrefix(name, letters)
	}):
		d.entry = letters
		return d, nil
	case utf8.RuneCountInString(letters) == 1:
		return d.answer(letters, d.entryAt)
	}
	return d.scored(d.session.AnswerName(letters, d.entryAt))
}

// answer scores text, one character answered at at, and shows the feedback.
func (d *drillScreen) answer(text string, at time.Time) (screen, tea.Cmd) {
	return d.scored(d.session.Answer(text, at))
}

// miss scores the prompt as wrong with no answer, and shows how it ended in the
// feedback.
func (d *drillScreen) miss(how string) (screen, tea.Cmd) {
	d.missed = how
	return d.scored(d.session.Miss(d.cfg.Now()))
}

// scored shows the feedback for res when ok reports an answer.
func (d *drillScreen) scored(res drill.Result, ok bool) (screen, tea.Cmd) {
	if !ok {
		return d, nil
	}
	d.result = &res
	d.phase = phaseFeedback
	d.save()
	return d, d.feedback(res)
}

func (d *drillScreen) next() (screen, tea.Cmd) {
	if d.course.Skill == drill.Listen || d.course.Skill == drill.Send {
		d.cfg.measureLatency()
	}
	p, ok := d.session.Next()
	if !ok {
		return d.finish()
	}
	d.prompt, d.result, d.missed, d.typed, d.played, d.item = p, nil, "", nil, false, nil
	d.spans = timing.Timeline(p.Words, d.durations)
	if d.keys != nil {
		d.keys.reset(d.cfg.sound())
	}
	d.notePrompt()
	if p.Intro {
		d.phase = phaseIntro
		return d, d.intro()
	}
	d.phase = phasePrompt
	return d, d.presentPrompt()
}

// presentPrompt starts or restarts the current prompt and expects its end.
func (d *drillScreen) presentPrompt() tea.Cmd {
	d.token++
	now := d.cfg.Now()
	length := timing.Total(d.spans)
	switch d.course.Skill {
	case drill.Listen:
		d.cfg.sound().Stop()
		if d.cfg.speaks() {
			d.setNoise(d.cfg.Settings.Noise)
		}
		lead := d.cfg.lead()
		d.sounding = d.cfg.sound().Play(d.spans, lead)
		d.expect(now.Add(lead + length + d.cfg.delay))
		return d.after(d.sounding, d.cfg.delay, endedMsg{d.token})
	case drill.Flash:
		d.expect(now.Add(compareGap + length))
		return d.flash(d.spans)
	default:
		d.expect(now)
		d.sayPrompt()
		return nil
	}
}

// expect sets when the prompt ends, unless it has played through: a replay
// leaves the response time running.
func (d *drillScreen) expect(end time.Time) {
	if !d.played {
		d.session.Expect(end)
	}
}

// flash schedules the lamp edges of spans. The lamp shows dark for compareGap
// first, so the learner sees the first mark begin, and a sending that Enter or
// Tab cut short stands apart from the next.
func (d *drillScreen) flash(spans []timing.Span) tea.Cmd {
	d.lit = false
	d.lampDue, d.lampLate = nil, 0
	now := d.cfg.Now()
	var cmds []tea.Cmd
	at := compareGap
	for _, s := range spans {
		d.lampDue = append(d.lampDue, now.Add(at))
		cmds = append(cmds, tick(at, lampMsg{d.token, s.Down}))
		at += s.Duration
	}
	d.lampDue = append(d.lampDue, now.Add(at))
	cmds = append(cmds, tick(at, lampMsg{d.token, false}), tick(at, endedMsg{d.token}))
	return tea.Batch(cmds...)
}

// intro presents a new character. A spoken line announces it and waits for
// Enter, so that its Morse does not sound under the speech.
func (d *drillScreen) intro() tea.Cmd {
	if d.cfg.speaks() {
		d.token++
		d.held = true
		d.setNoise(0)
		d.sayIntro()
		return nil
	}
	return d.playIntro()
}

func (d *drillScreen) playIntro() tea.Cmd {
	d.token++
	switch d.course.Skill {
	case drill.Send:
		// At 5 WPM a 0 sounds for longer than introHold.
		if d.cfg.speaks() && d.cfg.Sound == nil {
			return tick(0, nextMsg{d.token})
		}
		lead := d.cfg.lead()
		d.cfg.sound().Play(d.spans, lead)
		return tick(max(introHold, lead+timing.Total(d.spans)+d.cfg.delay), nextMsg{d.token})
	case drill.Read:
		return tick(introHold, nextMsg{d.token})
	case drill.Flash:
		twice := slices.Concat(d.spans, []timing.Span{{Duration: compareGap}}, d.spans)
		return tea.Batch(d.flash(twice), tick(compareGap+timing.Total(twice)+d.cfg.Settings.Pause(), nextMsg{d.token}))
	}
	d.cfg.sound().Stop()
	var done <-chan struct{}
	for i := range introRepeats {
		gap := d.cfg.lead()
		if i > 0 {
			gap = compareGap
		}
		done = d.cfg.sound().Play(d.spans, gap)
	}
	return d.after(done, d.cfg.delay+d.cfg.Settings.Pause(), nextMsg{d.token})
}

// feedback plays the comparison a wrong answer gets and returns the command
// that moves on, or nil when the feedback waits for Enter.
func (d *drillScreen) feedback(res drill.Result) tea.Cmd {
	d.token++
	if d.cfg.speaks() {
		return d.spokenFeedback()
	}
	done := d.compare(res)
	d.shown = d.cfg.Now()
	next := nextMsg{d.token}
	var again tea.Cmd
	if d.reflashes() {
		again = d.reflash()
	}
	if d.waitsForEnter() {
		return again
	}
	switch {
	case again != nil:
		return tea.Batch(again, tick(d.reflashHold(), next))
	case d.course.Skill == drill.Listen:
		return d.after(done, d.cfg.delay+d.cfg.Settings.Pause(), next)
	case d.course.Skill == drill.Send && res.Correct:
		return tick(sendHold, next)
	case d.course.Skill == drill.Send && done != nil:
		return d.after(done, d.cfg.delay+d.cfg.Settings.Pause(), next)
	case res.Correct:
		return tick(d.cfg.Settings.Pause(), next)
	}
	return tick(wrongHold, next)
}

// reflashes reports whether the feedback on screen shows a missed prompt on the
// lamp again, which Enter ends.
func (d *drillScreen) reflashes() bool {
	if d.course.Skill != drill.Flash || d.phase != phaseFeedback {
		return false
	}
	if d.item != nil {
		return !d.item.Full()
	}
	return !d.result.Correct
}

// reflash shows a missed prompt on the lamp again.
func (d *drillScreen) reflash() tea.Cmd {
	return d.flash(d.spans)
}

// reflashHold is how long the feedback stays up for the lamp to show a missed
// prompt again, unless Enter ends it.
func (d *drillScreen) reflashHold() time.Duration {
	return max(wrongHold, compareGap+timing.Total(d.spans)) + d.cfg.Settings.Pause()
}

// compare plays what a wrong answer gets: the prompt again in Send, and the
// prompt then the answer, when it has a pattern, in Listen. It returns a
// channel closed when the sound ends (in Listen, the prompt's own after a
// right answer), or nil when nothing plays.
func (d *drillScreen) compare(res drill.Result) <-chan struct{} {
	switch {
	case d.course.Skill == drill.Listen && res.Correct:
		return d.sounding
	case d.course.Skill == drill.Listen:
		replay := d.playAgain()
		if res.Answer.Pattern == "" {
			return replay
		}
		answer := timing.Timeline([]code.Word{{res.Answer}}, d.durations)
		return d.cfg.sound().Play(answer, compareGap)
	case d.course.Skill == drill.Send && !res.Correct:
		return d.playAgain()
	}
	return nil
}

// playAgain plays the prompt after compareGap, or once the key's name is over.
func (d *drillScreen) playAgain() <-chan struct{} {
	return d.cfg.sound().Play(d.spans, max(compareGap, d.cfg.lead()))
}

func (d *drillScreen) pause() screen {
	d.cfg.Log.Record("pause")
	d.token++
	d.held = false
	d.cfg.sound().Stop()
	d.setNoise(0)
	d.paused = d.phase
	d.phase = phasePaused
	d.lit = false
	d.typed, d.played = nil, false
	d.entry = ""
	if d.keys != nil {
		d.keys.reset(d.cfg.sound())
	}
	d.sayPause()
	return d
}

func (d *drillScreen) resume() (screen, tea.Cmd) {
	d.cfg.Log.Record("resume")
	if !d.cfg.speaks() {
		d.setNoise(d.cfg.Settings.Noise)
	}
	switch d.paused {
	case phasePrompt:
		// A pause would give more time to answer, so a time limit brings another
		// prompt.
		if d.cfg.answerTime(d.course) > 0 {
			return d.next()
		}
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
	d.cfg.sound().Stop()
	d.setNoise(0)
	if d.keys != nil {
		d.keys.detach(d.cfg.sound())
	}
	status := d.status
	if d.lostSound() {
		status = strings.TrimSpace(fmt.Sprintf("Audio stopped: %v\n%s", d.cfg.SoundError, status))
	}
	d.noteEnd()
	return newResults(d.cfg, d.session.Summary(), status), nil
}

// save records the last answer.
func (d *drillScreen) save() {
	d.noteAnswer()
	notice := d.cfg.keep("progress not saved", func(s Store) error {
		return s.Save(d.sitting, d.session.Answered(), d.cfg.Progress.Keying, d.cfg.Now())
	})
	if notice != "" {
		d.status = notice
	}
}

func (d *drillScreen) view() (string, *tea.Cursor) {
	if d.cfg.compact() {
		return d.compactView(), nil
	}
	standing := d.session.Standing()
	right, answered := d.session.Score()
	name := title(d.course)
	counted := english.PluralWord(2, d.course.Material.Counts(), "")
	level := fmt.Sprintf("level %2d of %d   ", standing.Level, utf8.RuneCountInString(standing.Order))
	if d.course.Material == drill.MyCalls {
		level = ""
	}
	header := lipgloss.PlaceHorizontal(6, lipgloss.Left, titleStyle.Render(name)) +
		fmt.Sprintf("   %s%s %3d/%d   correct %4s", level, counted, answered, d.session.Length(), percent(right, answered))

	rows := []string{header, "", panelStyle.Render(d.panel()), "", d.grid(standing)}
	if d.status != "" {
		rows = append(rows, clip(badStyle.Render(d.status), d.cfg.columns(), statusLines))
	}
	rows = append(rows, "", helpLine(d.cfg.columns(), d.bindings().help()...))
	return lipgloss.JoinVertical(lipgloss.Center, rows...), nil
}

// compactView draws the drill in the compact layout: the panel has no border,
// and the grid of characters goes. An error takes the lines the panel leaves,
// and the results show it again.
func (d *drillScreen) compactView() string {
	width := d.cfg.columns()
	centered := lipgloss.NewStyle().Width(width).Align(lipgloss.Center)
	help := centered.Render(helpLine(width, d.bindings().help()...))
	text := lipgloss.Wrap(d.panel(), d.size().inner, "")
	left := d.cfg.height - 1 - lipgloss.Height(help)
	text = clip(text, width, left)
	rows := []string{d.compactHeader(width)}
	height := max(min(left, left+lipgloss.Height(help)-helpLines, panelHeight), lipgloss.Height(text))
	if room := left - lipgloss.Height(text); d.status != "" && room > 0 {
		status := centered.Render(clip(badStyle.Render(d.status), width, room))
		height = min(height, left-lipgloss.Height(status))
		rows = append(rows, status)
	}
	rows = append(rows, centered.Height(height).AlignVertical(lipgloss.Center).Render(text), help)
	return lipgloss.JoinVertical(lipgloss.Center, rows...)
}

// compactHeader gives the drill's name, level, answers and score. A name that
// leaves them no room goes without its skill.
func (d *drillScreen) compactHeader(width int) string {
	right, answered := d.session.Score()
	length := fmt.Sprint(d.session.Length())
	// Padding keeps the centered line in place as the figures grow.
	figures := fmt.Sprintf("  %*d/%s  %4s", len(length), answered, length, percent(right, answered))
	if d.course.Material != drill.MyCalls {
		figures = " " + shortLevel(d.session.Standing()) + figures
	}
	name := title(d.course)
	if lipgloss.Width(name+figures) > width {
		name = d.course.Material.Label()
	}
	return titleStyle.Render(name) + figures
}

// size returns the size of what the panel holds in the window's layout.
func (d *drillScreen) size() panelSize {
	if d.cfg.compact() {
		return compactPanel
	}
	return fullPanel
}

func (d *drillScreen) panel() string {
	switch d.phase {
	case phaseReady:
		return "Get ready"
	case phasePaused:
		return "Paused"
	case phaseIntro:
		heading := "New character"
		if d.prompt.Word()[0].Prosign() {
			heading = "New prosign"
		}
		lines := []string{dimStyle.Render(heading), "", d.promptLine(goodStyle)}
		if d.course.Skill == drill.Flash {
			lines = append(lines, "", d.size().lamp(d.lit))
		}
		if d.course.Skill != drill.Listen {
			lines = append(lines, "", bars(d.spans, d.durations, d.size().inner))
		}
		return strings.Join(lines, "\n")
	case phaseFeedback:
		switch {
		case d.course.Material.Sequence():
			return d.itemPanel()
		case d.course.Skill == drill.Send:
			return d.sendPanel()
		}
		return d.feedbackPanel()
	}
	if d.keyingItem() {
		return d.keyingPanel()
	}
	if d.course.Material.Sequence() {
		return d.typingPanel()
	}
	if d.course.Skill == drill.Send {
		hint := "key the character shown"
		if d.prompt.Word()[0].Prosign() {
			hint = "key it as one character"
		}
		return d.promptLine(keyStyle) + "\n\n" + dimStyle.Render(hint)
	}
	var shown, hint string
	switch d.course.Skill {
	case drill.Listen:
		shown, hint = "?", "press the character you hear"
		if d.course.Material == drill.Prosigns {
			hint = "type the prosign you hear"
		}
	case drill.Flash:
		shown = d.size().lamp(d.lit)
	default:
		shown, hint = bars(d.spans, d.durations, d.size().inner), "press the character shown"
	}
	switch {
	case d.entry != "":
		return shown + "\n\n" + keyStyle.Render(d.entry)
	case hint == "":
		return shown
	}
	return shown + "\n\n" + dimStyle.Render(hint)
}

// promptLine shows the label of the prompt's one character in style, with
// the prompt's meaning beside it when it has one.
func (d *drillScreen) promptLine(style lipgloss.Style) string {
	line := style.Render(d.prompt.Word()[0].Label())
	if d.prompt.Meaning != "" {
		line += "  " + dimStyle.Render(d.prompt.Meaning)
	}
	return line
}

func (d *drillScreen) feedbackPanel() string {
	res := d.result
	if res.Correct {
		when := fmt.Sprintf("%.2f s", res.Response.Seconds())
		if res.Response < 0 {
			when = "before the end"
		}
		lines := []string{d.promptLine(goodStyle), "", dimStyle.Render("correct, " + when)}
		if d.course.Skill != drill.Listen {
			lines = append(lines, "", bars(d.spans, d.durations, d.size().inner))
		}
		if res.Unlocked != 0 {
			lines = append(lines, "", unlockedLine([]rune{res.Unlocked}))
		}
		return strings.Join(lines, "\n")
	}
	lines := []string{d.promptLine(badStyle)}
	pressed := "you pressed "
	if d.course.Material == drill.Prosigns {
		pressed = "you typed "
	}
	pressed += res.Answer.Label()
	if d.missed != "" {
		pressed = d.missed
	}
	pressed = dimStyle.Render(pressed)
	if d.course.Skill == drill.Listen {
		return strings.Join(append(lines, "", pressed), "\n")
	}
	answer := timing.Timeline([]code.Word{{res.Answer}}, d.durations)
	rows := strip([][]timing.Span{d.spans, answer}, d.durations.Dit, d.size().inner)
	if d.course.Skill == drill.Flash {
		lines = append(lines, "", d.size().lamp(d.lit), "", rows[0], pressed, dimStyle.Render(rows[1]))
		return strings.Join(lines, "\n")
	}
	lines = append(lines, "", rows[0], "", pressed, "", dimStyle.Render(rows[1]))
	return strings.Join(lines, "\n")
}

// grid shows the unlocked characters and lights the one just answered, by
// its pattern, so + lights AR.
func (d *drillScreen) grid(standing koch.Standing) string {
	var rows, cells []string
	width := 0
	for _, r := range standing.Characters() {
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

// help returns the keys that work now, or nil while a key can be an answer or
// Morse sounds. A Send prompt takes only the learner's own keys as an answer.
func (d *drillScreen) help() []key.Binding {
	if d.phase == phasePaused || d.held || d.waitsForEnter() || d.phase == phasePrompt && d.keys != nil {
		return d.bindings().help()
	}
	return nil
}

// keyingItem reports whether the drill keys a Sequence material, which
// keyer.Keying reads whole.
func (d *drillScreen) keyingItem() bool { return d.keys != nil && d.course.Material.Sequence() }

// waitsForEnter reports whether the feedback on screen stays up until Enter:
// a Send item's does; in Listen, a callsign's, generated or from the
// learner's list, a Q-code's, an abbreviation's and a phrase's; and in every
// skill, that of a prompt with a meaning, such as a prosign or =. Feedback that
// speaks waits, and a right answer that unlocks nothing says nothing unless its
// item was heard and has a meaning.
func (d *drillScreen) waitsForEnter() bool {
	if d.phase != phaseFeedback {
		return false
	}
	if d.cfg.speaks() {
		right, unlocked := d.outcome()
		return !right || unlocked != 0 || d.explains()
	}
	return d.keyingItem() || d.course.Skill == drill.Listen && d.course.Material.ListenWaits() || d.prompt.Meaning != ""
}

// bindings returns the drill's bindings, each enabled in the phases that take
// it: Tab replays in Listen and Flash, gives up under a time limit, and plays the comparison after spoken
// feedback, Backspace edits a typed sequence or a
// prosign's letters, Space submits a typed sequence except a phrase, which it
// types a space in, and the keyer's keys key in the prompt. A release finds
// its press in keyState.down in any phase, so the keyer keys here serve the
// help line.
func (d *drillScreen) bindings() drillKeyMap {
	k := drillKeys
	prompt := d.phase == phasePrompt
	if prompt && d.keys != nil {
		k.keyer = d.keys.bindings
	}
	k.start.SetEnabled(d.held)
	k.resume.SetEnabled(d.phase == phasePaused)
	k.end.SetEnabled(d.phase == phasePaused)
	k.pause.SetEnabled(d.phase != phasePaused)
	k.next.SetEnabled(d.waitsForEnter() || d.reflashes())
	k.done.SetEnabled(prompt && d.keyingItem())
	k.submit.SetEnabled(prompt && d.keys == nil && d.course.Material.Sequence())
	if d.course.Material == drill.Phrases {
		k.submit.SetKeys("enter")
	}
	k.erase.SetEnabled(k.submit.Enabled() || prompt && d.entry != "")
	limited := d.cfg.answerTime(d.course) > 0
	k.replay.SetEnabled(prompt && !limited && (d.course.Skill == drill.Listen || d.course.Skill == drill.Flash))
	k.giveUp.SetEnabled(prompt && limited)
	if d.cfg.speaks() && d.phase == phaseFeedback {
		right, _ := d.outcome()
		k.replay.SetEnabled(!right && d.cfg.Sound != nil)
	}
	return k
}

// after waits for done to close, then for extra, then delivers msg. A nil
// done waits for extra alone. An output that stops mid-timeline never closes
// done, so msg also comes once the sound still scheduled, extra and
// soundSlack have run out, whichever of the two comes first, and only once.
func (d *drillScreen) after(done <-chan struct{}, extra time.Duration, msg tea.Msg) tea.Cmd {
	if done == nil {
		return tick(extra, msg)
	}
	var sent atomic.Bool
	once := func(cmd tea.Cmd) tea.Cmd {
		return func() tea.Msg {
			m := cmd()
			if !sent.CompareAndSwap(false, true) {
				return nil
			}
			return m
		}
	}
	ended := func() tea.Msg {
		<-done
		time.Sleep(extra)
		return msg
	}
	limit := d.cfg.sound().Pending() + extra + soundSlack
	return tea.Batch(once(ended), once(tick(limit, msg)))
}

// lostSound reports whether the output stopped under a drill that cannot
// run without it, which the menu starts only with sound.
func (d *drillScreen) lostSound() bool {
	k := keyer.Straight
	if d.keys != nil {
		k = d.keys.keying.Kind()
	}
	return d.cfg.Sound == nil && needsSound(d.course.Skill, k)
}

// morseRune returns the character a key press types, as the drills show
// it, when the character has a Morse pattern.
func morseRune(msg tea.KeyPressMsg) (rune, bool) {
	text := answerText(msg)
	if utf8.RuneCountInString(text) != 1 {
		return 0, false
	}
	sym, ok := code.Character([]rune(text)[0])
	if !ok {
		return 0, false
	}
	return sym.Rune(), true
}

// answerText returns the printable text of a key press, or "" for repeats,
// for keys carrying ctrl or alt, and for keys with no text.
func answerText(msg tea.KeyPressMsg) string {
	if msg.IsRepeat || msg.Mod&(tea.ModCtrl|tea.ModAlt|tea.ModMeta|tea.ModSuper) != 0 {
		return ""
	}
	return msg.Text
}

// title names a drill: its skill, and its material when that is not
// characters.
func title(c drill.Course) string {
	name := c.Skill.Label()
	if c.Material != drill.Characters {
		name += " · " + c.Material.Label()
	}
	return name
}

// lamp draws the flash display, lit or dark. The dark lamp draws a light
// shade, so the two differ without color too, on a ground of its own, so they
// differ as much on a light terminal.
func (p panelSize) lamp(lit bool) string {
	glyph, color := "█", colorLamp
	if !lit {
		glyph, color = "░", colorShade
	}
	row := strings.Repeat(glyph, p.lampWidth)
	return lipgloss.NewStyle().Foreground(color).Background(colorUnlit).
		Render(strings.Join(slices.Repeat([]string{row}, p.lampHeight), "\n"))
}

// needsSound reports whether a drill of skill keyed with k cannot run without
// sound: Listen plays every prompt, and a paddle's elements come from the
// output's clock.
func needsSound(skill drill.Skill, k keyer.Kind) bool {
	return skill == drill.Listen || skill == drill.Send && k != keyer.Straight
}
