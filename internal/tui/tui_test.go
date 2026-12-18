package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

// testLatency is the output latency the harness reports.
const testLatency = 20 * time.Millisecond

type play struct {
	spans []timing.Span
	delay time.Duration
}

type fakeSound struct {
	plays   []play
	stops   int
	keys    []bool // SetKey calls in order
	keyer   audio.Keyer
	tones   [][2]float64
	toneErr error
	pending time.Duration
}

func (f *fakeSound) SetTone(frequency, volume float64) error {
	f.tones = append(f.tones, [2]float64{frequency, volume})
	return f.toneErr
}

func (f *fakeSound) SetKey(down bool) { f.keys = append(f.keys, down) }

func (f *fakeSound) SetKeyer(k audio.Keyer) { f.keyer = k }

func (f *fakeSound) Play(spans []timing.Span, delay time.Duration) <-chan struct{} {
	f.plays = append(f.plays, play{spans, delay})
	return make(chan struct{})
}

func (f *fakeSound) Stop() { f.stops++ }

func (f *fakeSound) Pending() time.Duration { return f.pending }

// fakeOutput is the stream the harness's sound fills.
type fakeOutput struct {
	latency time.Duration
	// latencyErr is the error a latency query returns, as when the sound
	// server is slow to reply.
	latencyErr error
	// err is the error that stopped the stream, as when the sound server
	// restarts.
	err     error
	queries int
}

func (f *fakeOutput) Latency() (time.Duration, error) {
	f.queries++
	return f.latency, f.latencyErr
}

func (f *fakeOutput) Err() error { return f.err }

type harness struct {
	t      *testing.T
	app    App
	sound  *fakeSound
	now    time.Time
	saves  int
	cfg    *Config
	ticks  []scheduled
	output *fakeOutput
}

// scheduled is a message the drill set a timer for, and when it falls due.
type scheduled struct {
	due time.Time
	msg tea.Msg
}

// lastTick returns the latest message of type T the drill scheduled.
func lastTick[T tea.Msg](h *harness) (T, time.Time, bool) {
	for _, s := range slices.Backward(h.ticks) {
		if msg, ok := s.msg.(T); ok {
			return msg, s.due, true
		}
	}
	var zero T
	return zero, time.Time{}, false
}

var (
	listenCharacters  = drill.Course{Kind: drill.Listen, Material: drill.Characters}
	listenGroups      = drill.Course{Kind: drill.Listen, Material: drill.Groups}
	listenProsigns    = drill.Course{Kind: drill.Listen, Material: drill.Prosigns}
	listenWords       = drill.Course{Kind: drill.Listen, Material: drill.Words}
	listenCallsigns   = drill.Course{Kind: drill.Listen, Material: drill.Callsigns}
	listenMyCalls     = drill.Course{Kind: drill.Listen, Material: drill.MyCalls}
	listenQCodes      = drill.Course{Kind: drill.Listen, Material: drill.QCodes}
	readCharacters    = drill.Course{Kind: drill.Read, Material: drill.Characters}
	flashCharacters   = drill.Course{Kind: drill.Flash, Material: drill.Characters}
	flashGroups       = drill.Course{Kind: drill.Flash, Material: drill.Groups}
	sendCharacters    = drill.Course{Kind: drill.Send, Material: drill.Characters}
	sendGroups        = drill.Course{Kind: drill.Send, Material: drill.Groups}
	sendProsigns      = drill.Course{Kind: drill.Send, Material: drill.Prosigns}
	sendWords         = drill.Course{Kind: drill.Send, Material: drill.Words}
	sendCallsigns     = drill.Course{Kind: drill.Send, Material: drill.Callsigns}
	sendMyCalls       = drill.Course{Kind: drill.Send, Material: drill.MyCalls}
	sendQCodes        = drill.Course{Kind: drill.Send, Material: drill.QCodes}
	sendAbbreviations = drill.Course{Kind: drill.Send, Material: drill.Abbreviations}
)

func newHarness(t *testing.T, progress *store.File) *harness {
	t.Helper()
	h := &harness{t: t, sound: &fakeSound{}, output: &fakeOutput{latency: testLatency}, now: testutil.T0}
	if progress == nil {
		progress = &store.File{Version: store.Version, Modes: map[string]*drill.Record{}}
	}
	h.cfg = &Config{
		Sound:    h.sound,
		Output:   h.output,
		Settings: store.DefaultSettings(),
		Saved:    store.DefaultSettings(),
		releases: true,
		Progress: progress,
		Save:     func(*store.File) error { h.saves++; return nil },
		Rand:     testutil.Rand(1, 2),
		Now:      func() time.Time { return h.now },
	}
	h.app = New(h.cfg)
	real := tick
	testutil.Swap(t, &tick, func(after time.Duration, msg tea.Msg) tea.Cmd {
		h.ticks = append(h.ticks, scheduled{h.now.Add(after), msg})
		return real(after, msg)
	})
	return h
}

func TestTheFirstMenuShowsTheNotice(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Notice = "first warning\nsecond warning"
	h.app = New(h.cfg)

	assert.Contains(t, h.view(), "first warning")
	assert.Contains(t, h.view(), "second warning")

	h.press("o")
	h.press("esc")
	require.IsType(t, &menu{}, h.app.current)
	assert.NotContains(t, h.view(), "first warning", "a later menu leaves the notice out")
}

func TestTheMenuWrapsAWideNotice(t *testing.T) {
	h := newHarness(t, nil)
	width := lipgloss.Width(h.view())
	h.cfg.Sound, h.cfg.SoundError = nil, errors.New("no device at /run/user/1000/pulse/native "+strings.Repeat("x", 120))
	h.cfg.Notice = "/home/learner/.config/morse/settings.json: unknown setting " + strings.Repeat("y", 120)
	h.app = New(h.cfg)

	assert.Equal(t, width, lipgloss.Width(h.view()), "the warnings wrap to the menu's width")
	assert.Contains(t, h.view(), "unknown setting")
	assert.Contains(t, strings.ReplaceAll(h.view(), "\n", ""), strings.Repeat("x", 30), "the audio error wraps too")
}

// rowKey returns the key that opens k's menu row.
func rowKey(t *testing.T, k drill.Kind) string {
	t.Helper()
	i := slices.IndexFunc(menuItems, func(item menuItem) bool { return item.kind == k })
	require.GreaterOrEqual(t, i, 0, "no menu row for %s", k)
	return menuItems[i].key
}

// start sets c's material on its menu row, presses the row's key, delivers
// the first prompt or introduction, and returns the drill. It forgets the
// sidetone calls made on the way.
func (h *harness) start(c drill.Course) *drillScreen {
	h.t.Helper()
	*h.cfg.Settings.Materials.For(c.Kind) = c.Material
	h.press(rowKey(h.t, c.Kind))
	h.advance()
	d := current[*drillScreen](h)
	require.Equal(h.t, c.Material, d.material)
	h.sound.keys = nil
	return d
}

// mute takes the audio away, as on a machine with no output device.
func (h *harness) mute() {
	h.cfg.Sound = nil
	h.cfg.SoundError = assert.AnError
}

// useKeyer sets the keyer, with key releases unless it is the tap paddle.
func (h *harness) useKeyer(k keyer.Kind) {
	h.cfg.Settings.Keyer = k
	h.cfg.releases = k != keyer.Tap
}

// seen returns progress whose modes have stats for their unlocked characters,
// so drills skip the introductions.
func seen(level int, kinds ...drill.Kind) *store.File {
	courses := make([]drill.Course, len(kinds))
	for i, k := range kinds {
		courses[i] = drill.Course{Kind: k, Material: drill.Characters}
	}
	return seenCourses(level, courses...)
}

// seenCourses returns progress with each course at level and an answer for
// each of its characters.
func seenCourses(level int, courses ...drill.Course) *store.File {
	f := &store.File{Version: store.Version, Modes: map[string]*drill.Record{}}
	for _, c := range courses {
		r := f.Record(c)
		r.Course.Level = level
		answer(r)
	}
	return f
}

// answer gives r an answer for each character unlocked, except those in
// unseen.
func answer(r *drill.Record, unseen ...rune) {
	for _, ch := range r.Course.Characters() {
		if !slices.Contains(unseen, ch) {
			r.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
		}
	}
}

func (h *harness) send(msg tea.Msg) tea.Cmd {
	h.t.Helper()
	model, cmd := h.app.Update(msg)
	h.app = model.(App)
	return cmd
}

func keyMsg(key string) tea.KeyPressMsg {
	switch key {
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	r := []rune(key)[0]
	return tea.KeyPressMsg{Code: r, Text: key}
}

// held returns a repeat of a key being held down.
func held(key string) tea.KeyPressMsg {
	k := keyMsg(key)
	k.IsRepeat = true
	return k
}

func (h *harness) press(key string) tea.Cmd {
	h.t.Helper()
	return h.send(keyMsg(key))
}

// current requires the screen on view to be a T and returns it.
func current[T screen](h *harness, msgAndArgs ...any) T {
	h.t.Helper()
	s, ok := h.app.current.(T)
	if !ok {
		require.FailNow(h.t, fmt.Sprintf("current screen is %T", h.app.current), msgAndArgs...)
	}
	return s
}

// view returns the screen without styling.
func (h *harness) view() string {
	return ansi.Strip(h.app.View().Content)
}

// advance delivers the drill's pending next prompt.
func (h *harness) advance() {
	h.t.Helper()
	h.send(nextMsg{current[*drillScreen](h).token})
}

func (h *harness) other(text string) string {
	if text == "K" {
		return "M"
	}
	return "K"
}

func TestMenuStartsListenDrill(t *testing.T) {
	h := newHarness(t, nil)
	assert.Contains(t, h.view(), "level 2 of 41")

	cmd := h.press("l")

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Listen, d.kind)
	assert.Equal(t, phaseReady, d.phase)
	assert.NotNil(t, cmd)
	assert.Contains(t, h.view(), "Get ready")
}

func TestListenIntroducesThenDrills(t *testing.T) {
	h := newHarness(t, nil)
	d := h.start(listenCharacters)
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Word[0].Text)
	assert.Len(t, h.sound.plays, introRepeats)
	assert.Contains(t, h.view(), "New character")

	h.advance()
	assert.Equal(t, "M", current[*drillScreen](h).prompt.Word[0].Text)

	h.advance()
	assert.Equal(t, phasePrompt, current[*drillScreen](h).phase)
	assert.Len(t, h.sound.plays, 2*introRepeats+1)
}

func TestPausedIntroPlaysAgain(t *testing.T) {
	h := newHarness(t, nil)
	d := h.start(listenCharacters)
	require.Equal(t, phaseIntro, d.phase)
	h.press("esc")
	require.Equal(t, phasePaused, d.phase)

	h.press("enter")

	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Word[0].Text, "the paused character comes in again")
	assert.Len(t, h.sound.plays, 2*introRepeats)
	h.advance()
	assert.Equal(t, "M", d.prompt.Word[0].Text)
}

func TestDrillGridWraps(t *testing.T) {
	h := newHarness(t, seen(41, drill.Listen))
	h.start(listenCharacters)

	lines := strings.Split(h.view(), "\n")
	assert.LessOrEqual(t, len(lines), 24)
	var rows []string
	for _, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
		rows = append(rows, strings.TrimSpace(line))
	}

	assert.Contains(t, rows, "K  M  U  R  E  S  N  A  P  T  L  W  I  .  J  Z  =  F  O  Y  ,  V  G  5  /  Q")
	assert.Contains(t, rows, "9  2  H  3  8  B  ?  4  7  C  1  D  6  0  X")
}

func TestGridLightsTheAnswerByPattern(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	d := h.start(listenProsigns)
	plus, _ := code.Character('+')
	d.phase, d.result = phaseFeedback, &drill.Result{Answer: plus}

	assert.Contains(t, d.grid(d.session.Course()), litCellStyle.Render("AR"), "+ sends AR's pattern")
}

func TestReadWrongAnswerDrawsOneScale(t *testing.T) {
	h := newHarness(t, seen(41, drill.Read))
	d := h.start(readCharacters)
	zero, _ := code.Character('0')
	e, _ := code.Character('E')
	d.spans = timing.Timeline([]code.Word{{zero}}, d.durations)
	d.phase, d.result = phaseFeedback, &drill.Result{Prompt: zero, Answer: e}

	var drawn []string
	for line := range strings.SplitSeq(ansi.Strip(d.feedbackPanel()), "\n") {
		if strings.Contains(line, "▄") {
			drawn = append(drawn, line)
		}
	}
	require.Len(t, drawn, 2)
	assert.Equal(t, 38, utf8.RuneCountInString(drawn[0]), "0 takes 19 dits at two cells a dit")
	assert.Equal(t, 38, utf8.RuneCountInString(drawn[1]), "the answer pads to the prompt's width")
	assert.Equal(t, "▄▄", strings.TrimSpace(drawn[1]), "E draws on the same scale")
}

func TestReadTabKeepsTheResponseClock(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	d := h.start(readCharacters)
	h.now = h.now.Add(3 * time.Second)
	h.press("tab")
	h.now = h.now.Add(200 * time.Millisecond)

	h.press(d.prompt.Word[0].Text)

	require.NotNil(t, d.result)
	assert.Equal(t, 3200*time.Millisecond, d.result.Response)
}

func TestCorrectFeedbackDrawsThePatternOutsideListen(t *testing.T) {
	for k, bars := range map[drill.Kind]bool{drill.Listen: false, drill.Read: true, drill.Flash: true} {
		h := newHarness(t, seen(2, k))
		h.press(string(k[:1]))
		h.advance()
		d := current[*drillScreen](h)
		d.phase, d.result = phaseFeedback, &drill.Result{Prompt: d.prompt.Word[0], Answer: d.prompt.Word[0], Correct: true}

		assert.Equal(t, bars, strings.Contains(d.feedbackPanel(), "▄"), k)
	}
}

func TestListenCorrectAnswer(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	length := timing.Total(d.spans)
	h.now = h.now.Add(length + testLatency + 300*time.Millisecond)

	h.press(d.prompt.Word[0].Text)

	require.NotNil(t, d.result)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 300*time.Millisecond, d.result.Response)
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, 1, h.saves)
	assert.Len(t, h.sound.plays, 1, "a correct answer replays nothing")
	assert.Contains(t, h.view(), "correct, 0.30 s")
}

func TestDrillReportsAFailedProgressSave(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.cfg.Save = func(*store.File) error { return errors.New("disk full") }
	d := h.start(listenCharacters)

	h.press(d.prompt.Word[0].Text)

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "progress not saved: disk full")
}

func TestListenAnswerDuringPlaybackScores(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	h.now = h.now.Add(50 * time.Millisecond)

	h.press(d.prompt.Word[0].Text)

	require.NotNil(t, d.result)
	assert.True(t, d.result.Correct)
	assert.Negative(t, d.result.Response)
	assert.Contains(t, h.view(), "before the end")
}

func TestListenWrongAnswerReplaysBoth(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	wrong := h.other(d.prompt.Word[0].Text)

	h.press(wrong)

	require.NotNil(t, d.result)
	assert.False(t, d.result.Correct)
	require.Len(t, h.sound.plays, 3)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	sym, _ := code.Character([]rune(wrong)[0])
	assert.Equal(t, play{timing.Timeline([]code.Word{{sym}}, d.durations), compareGap}, h.sound.plays[2])
	assert.Contains(t, h.view(), "you pressed "+wrong)
}

func TestControlKeysAreNotAnswers(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)

	h.send(tea.KeyPressMsg{Code: 'k', Text: "k", Mod: tea.ModAlt})
	h.press("#")
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})

	assert.Nil(t, current[*drillScreen](h).result, "alt+k, # and F1 are no answers")
	assert.Equal(t, phasePrompt, current[*drillScreen](h).phase)
}

func TestTabReplaysAndIgnoresStaleEnd(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	stale := d.token

	h.press("tab")

	assert.Len(t, h.sound.plays, 2)
	assert.Positive(t, h.sound.stops)
	assert.NotEqual(t, stale, d.token)
	h.now = h.now.Add(10 * time.Second)
	h.send(endedMsg{stale})
	h.now = h.now.Add(-10*time.Second + 100*time.Millisecond)
	h.press(d.prompt.Word[0].Text)
	assert.Negative(t, d.result.Response, "the stale end did not move the expected end")
}

// listenItems holds two Listen materials whose answer is a typed item, each
// with a progress file that opens it and an answer to type.
var listenItems = []struct {
	course   drill.Course
	progress func() *store.File
	answer   string
}{
	{listenGroups, func() *store.File { return seenCourses(2, listenGroups) }, "KM"},
	{listenWords, seenWords, "MA"},
}

func TestItemTabReplayKeepsTheAnswer(t *testing.T) {
	for _, tc := range listenItems {
		t.Run(tc.course.Key(), func(t *testing.T) {
			h := newHarness(t, tc.progress())
			d := h.start(tc.course)
			h.typeText(tc.answer)
			h.ended()

			h.press("tab")

			assert.Len(t, h.sound.plays, 2)
			assert.Equal(t, tc.answer, string(d.typed))
			h.press("enter")
			assert.Equal(t, phasePrompt, d.phase, "the replay has not ended")
			h.ended()
			h.press("enter")
			assert.Equal(t, phaseFeedback, d.phase)
		})
	}
}

func TestItemPauseClearsTheAnswerAndResumeReplays(t *testing.T) {
	for _, tc := range listenItems {
		t.Run(tc.course.Key(), func(t *testing.T) {
			h := newHarness(t, tc.progress())
			d := h.start(tc.course)
			h.typeText(tc.answer)

			h.press("esc")
			assert.Equal(t, phasePaused, d.phase)
			h.press("enter")

			assert.Equal(t, phasePrompt, d.phase)
			assert.Empty(t, d.typed)
			assert.Len(t, h.sound.plays, 2, "resuming plays the item again")
		})
	}
}

func TestPauseResumeAndEnd(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)

	h.press("esc")
	d := current[*drillScreen](h)
	assert.Equal(t, phasePaused, d.phase)
	assert.Contains(t, h.view(), "Paused")
	h.press("k")
	assert.Nil(t, d.result, "paused drills take no answers")

	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase)
	assert.Len(t, h.sound.plays, 2, "resuming replays the prompt")

	h.press("esc")
	h.press("esc")
	current[*results](h)
	assert.Contains(t, h.view(), "Listen session")

	h.press("enter")
	current[*menu](h)
}

func TestSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seen(3, drill.Read))
	h.cfg.Settings.Session = 3
	d := h.start(readCharacters)
	for range 3 {
		assert.Contains(t, h.view(), bars(d.spans, d.durations))
		h.press(d.prompt.Word[0].Text)
		h.advance()
	}

	r := current[*results](h)
	assert.Equal(t, 3, r.summary.Correct)
	assert.Contains(t, h.view(), "3 answers, 3 correct (100%)")
	assert.Empty(t, h.sound.plays, "read drills play no sound")
}

func TestFlashLamp(t *testing.T) {
	h := newHarness(t, seen(2, drill.Flash))
	d := h.start(flashCharacters)

	h.send(lampMsg{d.token, true})
	assert.True(t, d.lit)
	lit := withoutColor(t, h.app.View().Content)
	assert.Contains(t, lit, strings.Repeat("█", 12))
	assert.NotContains(t, lit, "░")
	h.send(lampMsg{d.token - 1, false})
	assert.True(t, d.lit, "stale lamp edge ignored")
	h.send(lampMsg{d.token, false})
	assert.False(t, d.lit)
	dark := withoutColor(t, h.app.View().Content)
	assert.NotEqual(t, lit, dark, "the lamps differ under NO_COLOR")
	assert.Contains(t, dark, strings.Repeat("░", 12))
	assert.NotContains(t, dark, "█")
}

// withoutColor returns s as a terminal under NO_COLOR receives it: text
// decorations without colors.
func withoutColor(t *testing.T, s string) string {
	t.Helper()
	var b strings.Builder
	w := colorprofile.Writer{Forward: &b, Profile: colorprofile.ASCII}
	_, err := w.WriteString(s)
	require.NoError(t, err)
	return b.String()
}

func TestUnlockShowsAndIntroduces(t *testing.T) {
	progress := seen(2, drill.Listen)
	testutil.Fill(&progress.Modes["listen"].Course, koch.Window-1)
	h := newHarness(t, progress)
	h.start(listenCharacters)

	h.press(current[*drillScreen](h).prompt.Word[0].Text)

	assert.Equal(t, 'U', current[*drillScreen](h).result.Unlocked)
	assert.Contains(t, h.view(), "Unlocked U")
	h.advance()
	assert.Equal(t, phaseIntro, current[*drillScreen](h).phase)
	assert.Equal(t, "U", current[*drillScreen](h).prompt.Word[0].Text)
}

func TestLevelSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	progress := seen(2, drill.Listen)
	testutil.Fill(&progress.Modes["listen"].Course, koch.Window-1)
	h := newHarness(t, progress)
	h.cfg.Save = func(f *store.File) error { return store.Save(path, f) }
	h.start(listenCharacters)
	h.press(current[*drillScreen](h).prompt.Word[0].Text)

	loaded, err := store.Load(path)
	require.NoError(t, err)
	restarted := newHarness(t, loaded)

	assert.Contains(t, restarted.view(), "level 3 of 41  K M U")
}

func TestListenNeedsSound(t *testing.T) {
	for _, m := range []drill.Material{drill.Characters, drill.Groups, drill.Prosigns} {
		h := newHarness(t, nil)
		h.mute()
		h.cfg.Settings.Materials.Listen = m

		h.press("l")

		current[*menu](h, m)
		assert.Contains(t, h.view(), "Listen needs audio", m)
	}
}

func TestCtrlCQuitsFromDrill(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)

	cmd := h.press("ctrl+c")

	require.NotNil(t, cmd)
	assert.Equal(t, tea.Quit(), cmd())
}

func TestMenuShowsTheSessionLength(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Session = 1
	assert.Contains(t, h.view(), "1 answer per session")
	h.cfg.Settings.Session = 1000
	assert.Contains(t, h.view(), "1000 answers per session", "the -session flag allows more than the settings screen's 500")
}

func TestNoteReleases(t *testing.T) {
	press, release := tea.KeyPressMsg{Code: 'a', Text: "a"}, tea.KeyReleaseMsg{Code: 'a', Text: "a"}
	assert.False(t, noteReleases(false, press))
	assert.True(t, noteReleases(false, release))
	assert.True(t, noteReleases(true, press), "a release seen once stays seen")
	assert.True(t, noteReleases(false, tea.KeyboardEnhancementsMsg{Flags: 3}), "flags 3 report event types")
	assert.False(t, noteReleases(false, tea.KeyboardEnhancementsMsg{Flags: 1}))
	assert.True(t, noteReleases(true, tea.KeyboardEnhancementsMsg{Flags: 1}), "a reply without event types keeps a release seen before it")
}

func TestSilentSoundPlaysNothing(t *testing.T) {
	cfg := &Config{}
	s := cfg.sound()
	assert.Equal(t, silent{}, s)
	assert.Nil(t, s.Play([]timing.Span{{Down: true, Duration: time.Second}}, 0), "after reads nil as a sound already over")
	require.NoError(t, s.SetTone(600, 0.5))
	s.Stop()
	s.SetKey(true)
	s.SetKeyer(nil)

	f := &fakeSound{}
	cfg.Sound = f
	assert.Same(t, f, cfg.sound())
}

func TestPluralsMatchEveryNoun(t *testing.T) {
	nouns := []string{"answer", "group", "contact"}
	for _, m := range drill.Offers(drill.Listen) {
		if n := m.Noun(); n != "" {
			nouns = append(nouns, n)
		}
	}
	for _, n := range nouns {
		assert.Equal(t, "1 "+n, count(1, n))
		assert.Equal(t, "2 "+n+"s", count(2, n))
	}
	assert.Equal(t, "1200 answers", count(1200, "answer"), "the number stays plain, as the drill header writes it")
}

func TestDrillHeaderPadsAShortName(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	h.press("r")
	h.advance()

	assert.Equal(t, "Read     level  2 of 41   answers   0/50   correct    -", strings.Split(h.view(), "\n")[0])
}

func TestResultsReadTheirOwnCourse(t *testing.T) {
	h := newHarness(t, seen(5, drill.Read))
	h.press("l")
	h.advance()
	h.press("esc")
	h.press("esc")

	current[*results](h)
	assert.Contains(t, h.view(), "level 2 of 41  K M  (not started)", "Read's answers start no Listen course")
}

func TestPercent(t *testing.T) {
	assert.Equal(t, "-", percent(0, 0))
	assert.Equal(t, "66%", percent(2, 3), "it rounds down")
	assert.Equal(t, "100%", percent(5, 5))
}

func TestEveryMenuRowHasADescription(t *testing.T) {
	require.Len(t, menuItems, len(drill.Kinds))
	choices := 0
	for _, item := range menuItems {
		assert.NotEmpty(t, item.key, item.kind)
		assert.Equal(t, drill.Offers(item.kind), materialsOf(item), item.kind)
		for _, c := range item.materials {
			assert.NotEmpty(t, c.about, "%s %s", item.kind, c.material)
			choices++
		}
	}
	assert.Len(t, about, choices, "every description has its row")
}

func materialsOf(item menuItem) []drill.Material {
	out := make([]drill.Material, len(item.materials))
	for i, c := range item.materials {
		out[i] = c.material
	}
	return out
}

func TestMenuNavigation(t *testing.T) {
	h := newHarness(t, nil)

	h.press("down")
	h.press("j")
	h.press("enter")

	assert.Equal(t, drill.Flash, current[*drillScreen](h).kind)
}

func TestMenuCycleKeepsAFlagOverride(t *testing.T) {
	h := newHarness(t, nil)
	var saved []store.Settings
	h.cfg.SaveSettings = func(s store.Settings) error { saved = append(saved, s); return nil }
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run

	h.press("right")

	require.Len(t, saved, 1)
	assert.Equal(t, drill.Groups, saved[0].Materials.Listen)
	assert.InDelta(t, 20, saved[0].WPM, 0, "the flag's speed stays out of the file")
	assert.InDelta(t, 30, h.cfg.Settings.WPM, 0, "and stays in effect")
}

func TestMenuCycleReportsAFailedSave(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.SaveSettings = func(store.Settings) error { return errors.New("disk full") }

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Listen, "the choice holds for this run")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	h.cfg.SaveSettings = func(store.Settings) error { return nil }
	h.press("right")
	assert.NotContains(t, h.view(), "settings not saved", "a later save clears the notice")
}

func TestMenuCyclesAndSavesListenMaterial(t *testing.T) {
	h := newHarness(t, nil)
	var saved []store.Settings
	h.cfg.SaveSettings = func(s store.Settings) error { saved = append(saved, s); return nil }
	assert.Contains(t, h.view(), "Listen  ‹ Characters ›     hear a character")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Listen)
	require.Len(t, saved, 1)
	assert.Equal(t, drill.Groups, saved[0].Materials.Listen)
	view := h.view()
	assert.Contains(t, view, "Listen  ‹ Groups ›         hear groups of five characters, type them")
	assert.Contains(t, view, "Read      Characters       see a character's pattern")

	h.press("right")
	assert.Equal(t, drill.Prosigns, h.cfg.Settings.Materials.Listen)
	view = h.view()
	assert.Contains(t, view, "Listen  ‹ Prosigns ›       hear a prosign, type its letters")
	assert.Contains(t, view, "level 2 of 11  AR SK  (not started)", "open from the start")
	h.press("right")
	assert.Equal(t, drill.Words, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Callsigns, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.MyCalls, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.QCodes, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Abbreviations, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Listen, "right wraps around")
	h.press("left")
	assert.Equal(t, drill.Abbreviations, h.cfg.Settings.Materials.Listen)
	assert.Len(t, saved, 9)
}

func TestMenuLocksWordsWithoutACharacterCourse(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Materials.Listen = drill.Words

	h.press("l")

	assert.Contains(t, h.view(), "locked until characters reach level 8 (now 2)")
	assert.Empty(t, h.cfg.Progress.Modes)
}

func TestMenuLocksMaterialsBelowTheirLevel(t *testing.T) {
	for _, tc := range []struct {
		course      drill.Course
		level       int
		row, locked string
		notice      string
	}{
		{listenWords, 7, "Listen  ‹ Words ›          opens at Listen level 8", "locked until characters reach level 8 (now 7)", "Words open when Listen characters reach level 8."},
		{listenCallsigns, 23, "Listen  ‹ Callsigns ›      opens at Listen level 24", "locked until characters reach level 24 (now 23)", "Callsigns open when Listen characters reach level 24."},
		{listenQCodes, 25, "Listen  ‹ Q-codes ›        opens at Listen level 26", "locked until characters reach level 26 (now 25)", "Q-codes open when Listen characters reach level 26."},
		{sendWords, 7, "Send      Words            opens at Send level 8", "locked until characters reach level 8 (now 7)", "Words open when Send characters reach level 8."},
	} {
		t.Run(tc.course.Key(), func(t *testing.T) {
			h := newHarness(t, seen(tc.level, tc.course.Kind))
			*h.cfg.Settings.Materials.For(tc.course.Kind) = tc.course.Material
			view := h.view()
			assert.Contains(t, view, tc.row)
			assert.Contains(t, view, tc.locked)

			h.press(rowKey(t, tc.course.Kind))

			current[*menu](h, "the menu stays open")
			assert.Contains(t, h.view(), tc.notice)
			assert.NotContains(t, h.cfg.Progress.Modes, tc.course.Key(), "a locked course starts no record")
		})
	}
}

func TestMenuOpensWordsAtTheirLevel(t *testing.T) {
	h := newHarness(t, seen(8, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Words
	view := h.view()
	assert.Contains(t, view, "Listen  ‹ Words ›          hear a word, type it")
	assert.Contains(t, view, "level 8 of 26")

	h.press("l")

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Words, d.material)
	assert.Equal(t, koch.Progress{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, d.session.Course())
}

func TestMenuIgnoresHeldQuitKeys(t *testing.T) {
	h := newHarness(t, nil)

	for _, key := range []string{"esc", "q"} {
		assert.Nil(t, h.send(held(key)), key)
	}

	current[*menu](h)
}

func TestMenuRowWithOneMaterialIgnoresLeftAndRight(t *testing.T) {
	h := newHarness(t, nil)
	saves := 0
	h.cfg.SaveSettings = func(store.Settings) error { saves++; return nil }
	h.press("down")

	h.press("right")
	h.press("left")

	assert.Equal(t, store.Materials{}, h.cfg.Settings.Materials)
	assert.Zero(t, saves)
	assert.NotContains(t, h.view(), "‹")
}

func TestMenuStartsTheSavedMaterial(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Groups

	h.press("l")
	h.advance()

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Groups, d.material)
	assert.Len(t, d.prompt.Word, drill.GroupLength)
}

func TestMenuProgressFollowsTheMaterial(t *testing.T) {
	progress := seen(10, drill.Listen)
	progress.Record(listenGroups).Course.Level = 3
	h := newHarness(t, progress)
	assert.Contains(t, h.view(), "level 10 of 41")

	h.press("right")

	assert.Contains(t, h.view(), "level 3 of 41")
	assert.NotContains(t, h.view(), "level 10 of 41")
}

func TestMenuDoesNotCreateACourse(t *testing.T) {
	h := newHarness(t, nil)

	h.press("right")
	_ = h.app.View()

	assert.Empty(t, h.cfg.Progress.Modes)
}

func TestMenuShowsCharactersForAMaterialTheRowLacks(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	h.cfg.Settings.Materials.Read = drill.Groups

	h.press("r")
	h.advance()

	assert.Equal(t, drill.Characters, current[*drillScreen](h).material)
}

func TestBars(t *testing.T) {
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	k, _ := code.Character('K')

	assert.Equal(t, "▄▄▄▄▄▄  ▄▄  ▄▄▄▄▄▄", bars(timing.Timeline([]code.Word{{k}}, d), d))
}

func TestBarsFitThePanel(t *testing.T) {
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	cl, _ := code.Prosign("CL")
	sos, _ := code.Prosign("SOS")

	assert.Equal(t, panelInner, utf8.RuneCountInString(bars(timing.Timeline([]code.Word{{cl}}, d), d)), "CL fits at two cells a dit")
	assert.Equal(t, panelInner, utf8.RuneCountInString(bars(timing.Timeline([]code.Word{{sos}}, d), d)), "SOS draws narrower")
}

// everyCharacter returns a summary row for each character of the course
// order, each with fewer right than the one before.
func everyCharacter() []drill.CharSummary {
	var chars []drill.CharSummary
	for i, r := range koch.Order {
		chars = append(chars, drill.CharSummary{Text: string(r), Answers: 50, Correct: 50 - i})
	}
	return chars
}

func TestResultsFitEveryCharacter(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Kind: drill.Listen, Answers: 500, Correct: 480, Chars: everyCharacter(), Unlocked: []rune("0X")}
	sum.Course = koch.Progress{Order: koch.Order, Level: 41}

	lines := strings.Split(ansi.Strip(newResults(h.cfg, sum, drill.Characters, "").view()), "\n")

	assert.LessOrEqual(t, len(lines), 24)
	var rows []string
	for _, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
		rows = append(rows, strings.TrimSpace(line))
	}
	assert.Contains(t, rows, "K  ██████████  50/50    J  ███████░░░  36/50    H  ████░░░░░░  22/50")
	assert.Contains(t, rows, ".  ███████░░░  37/50    2  ████░░░░░░  23/50", "three columns of 14, 14 and 13")
	assert.Contains(t, rows, "Unlocked 0 X")
}

func TestResultsPadProsigns(t *testing.T) {
	h := newHarness(t, nil)
	var chars []drill.CharSummary
	for i, r := range []rune(koch.Prosigns) {
		chars = append(chars, drill.CharSummary{Text: string(r), Answers: 50, Correct: 50 - i})
	}
	sum := drill.Summary{Kind: drill.Listen, Answers: 550, Correct: 495, Chars: chars, Unlocked: []rune{code.SOS}}
	sum.Course = koch.Progress{Order: koch.Prosigns, Level: 11}

	var rows []string
	for line := range strings.SplitSeq(ansi.Strip(newResults(h.cfg, sum, drill.Prosigns, "").view()), "\n") {
		rows = append(rows, strings.TrimSpace(line))
	}
	assert.Contains(t, rows, "AR   ████████████████████  50/50", "labels pad to SOS's width")
	assert.Contains(t, rows, "SOS  ████████████████░░░░  40/50")
	assert.Contains(t, rows, "Unlocked SOS")
	assert.Contains(t, rows, "level 11 of 11  … AS SN CL HH CT SOS  (course complete)")
}

func TestResultsBalanceTheColumns(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Kind: drill.Listen, Answers: 50, Correct: 40, Chars: everyCharacter()[:charRows+1]}
	sum.Course = koch.Progress{Order: koch.Order, Level: 15}

	var rows []string
	for line := range strings.SplitSeq(ansi.Strip(newResults(h.cfg, sum, drill.Characters, "").view()), "\n") {
		rows = append(rows, strings.TrimSpace(line))
	}

	assert.Contains(t, rows, "K  ██████████  50/50    P  ████████░░  42/50", "15 characters split 8 and 7")
	assert.Contains(t, rows, "A  ████████░░  43/50")
}

func TestResultsOneColumnKeepsLongBars(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Kind: drill.Listen, Answers: 50, Correct: 40, Chars: everyCharacter()[:charRows]}
	sum.Course = koch.Progress{Order: koch.Order, Level: 14}

	var rows []string
	for line := range strings.SplitSeq(ansi.Strip(newResults(h.cfg, sum, drill.Characters, "").view()), "\n") {
		rows = append(rows, strings.TrimSpace(line))
	}

	assert.Contains(t, rows, "K  ████████████████████  50/50")
	assert.Contains(t, rows, ".  ██████████████░░░░░░  37/50", "the 14th character keeps one column")
}

func TestProgressLineListsTheNewestCharacters(t *testing.T) {
	for level, want := range map[int]string{
		2:  "level 2 of 41  K M",
		10: "level 10 of 41  K M U R E S N A P T",
		11: "level 11 of 41  … M U R E S N A P T L",
		41: "level 41 of 41  … B ? 4 7 C 1 D 6 0 X  (course complete)",
	} {
		assert.Equal(t, want, progressLine(koch.Progress{Order: koch.Order, Level: level}, true), level)
	}
	full := koch.Progress{Order: koch.Order, Level: 41}
	testutil.Fill(&full, koch.Window)
	assert.Equal(t, "level 41 of 41  … B ? 4 7 C 1 D 6 0 X  (last 50: 100%, course complete)", progressLine(full, true))
	assert.Equal(t, "level 11 of 11  … AS SN CL HH CT SOS  (course complete)", progressLine(koch.Progress{Order: koch.Prosigns, Level: 11}, true),
		"six prosigns fit the 19 columns")
}

func TestProgressLineShowsAccuracyOnceAnswered(t *testing.T) {
	assert.Equal(t, "level 2 of 11  AR SK  (not started)", progressLine(koch.Progress{Order: koch.Prosigns, Level: 2}, false))
	assert.Equal(t, "level 5 of 41  K M U R E", progressLine(koch.Progress{Order: koch.Order, Level: 5}, true),
		"a new level")
	p := koch.Progress{Order: koch.Order, Level: 5, Recent: []bool{true, true, false}}
	assert.Equal(t, "level 5 of 41  K M U R E  (last 3: 66%)", progressLine(p, true))
}

func TestMenuFitsACompleteCourse(t *testing.T) {
	progress := seen(41, drill.Listen)
	testutil.Fill(&progress.Modes["listen"].Course, koch.Window)
	h := newHarness(t, progress)

	for line := range strings.SplitSeq(h.view(), "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

// messagesOf runs cmd, and each command of a batch, and returns their
// messages.
func messagesOf(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var out []tea.Msg
		for _, c := range batch {
			out = append(out, messagesOf(c)...)
		}
		return out
	}
	return []tea.Msg{msg}
}

func TestAppShowsANewerRelease(t *testing.T) {
	h := newHarness(t, nil)
	calls := 0
	h.cfg.NewerRelease = func() string { calls++; return "v9.0.0" }
	h.cfg.ReleasePage = "https://github.com/sss7526/morse/releases/latest"

	cmd := h.app.Init()
	assert.Zero(t, calls, "Init leaves the request to its command, off the update loop")
	msgs := messagesOf(cmd)

	assert.Equal(t, 1, calls)
	require.Contains(t, msgs, releaseMsg("v9.0.0"))
	h.send(releaseMsg("v9.0.0"))
	assert.Equal(t, "v9.0.0", h.cfg.newerVersion)
	view := h.view()
	assert.Contains(t, view, "morse v9.0.0 is out: https://github.com/sss7526/morse/releases/latest")
	for line := range strings.SplitSeq(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestAppNoNewerRelease(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.NewerRelease = func() string { return "" }

	for _, msg := range messagesOf(h.app.Init()) {
		h.send(msg)
	}

	assert.NotContains(t, h.view(), "is out")
}

func TestAppSkipsTheCheckWhenOff(t *testing.T) {
	h := newHarness(t, nil)
	calls := 0
	h.cfg.NewerRelease = func() string { calls++; return "v9.0.0" }
	h.cfg.Settings.UpdateCheck = false

	msgs := messagesOf(h.app.Init())

	assert.NotContains(t, msgs, releaseMsg("v9.0.0"))
	assert.Zero(t, calls)
}

func TestAppWithoutAChecker(t *testing.T) {
	h := newHarness(t, nil)

	assert.Empty(t, messagesOf(h.app.Init()))
}

func TestMenuHidesTheReleaseWhenTheCheckIsOff(t *testing.T) {
	h := newHarness(t, nil)
	h.send(releaseMsg("v9.0.0"))
	require.Contains(t, h.view(), "morse v9.0.0 is out")

	h.cfg.Settings.UpdateCheck = false

	assert.NotContains(t, h.view(), "is out")
}

func TestFeedbackHolds(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	d := h.start(readCharacters)
	h.typeAnswer(d.prompt.Word[0])
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due, "a right Read answer holds for the pause")

	h.advance()
	h.press(h.other(d.prompt.Word[0].Text))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(wrongHold), due, "a wrong one holds for the correction")

	h = newHarness(t, seen(2, drill.Send))
	d = h.start(sendCharacters)
	h.keyStraight(d.prompt.Word[0].Pattern)
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(sendHold), due, "a right Send answer holds to show its timing")

	h.advance()
	h.ticks = nil
	h.sound.pending = 300 * time.Millisecond
	h.keyStraight(wrongPattern(d.prompt.Word[0].Pattern))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(300*time.Millisecond+testLatency+h.cfg.Settings.Pause()+soundSlack), due,
		"a wrong Send answer waits for the code to play again, and no longer than soundSlack past its end")

	h = newHarness(t, seen(2, drill.Send))
	d = h.start(sendCharacters)
	h.mute()
	h.keyStraight(wrongPattern(d.prompt.Word[0].Pattern))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(wrongHold), due, "without sound a wrong Send answer holds for the correction")

	h = newHarness(t, seen(2, drill.Listen))
	d = h.start(listenCharacters)
	h.ticks = nil
	h.typeAnswer(d.prompt.Word[0])
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(testLatency+h.cfg.Settings.Pause()+soundSlack), due,
		"a right Listen answer waits for the character to finish playing, and no longer than soundSlack past its end")
}

func TestLetterFeedbackMovesOn(t *testing.T) {
	h := newHarness(t, progressOver(listenCharacters, "KM"))
	h.start(listenCharacters)
	d := h.promptFor("K")

	h.press("K")

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.waitsForEnter())
}
