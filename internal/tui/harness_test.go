package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/store/storetest"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

// testLatency is the output latency the harness reports.
const testLatency = 20 * time.Millisecond

const ms = time.Millisecond

var (
	listenCharacters  = drill.Course{Skill: drill.Listen, Material: drill.Characters}
	listenGroups      = drill.Course{Skill: drill.Listen, Material: drill.Groups}
	listenProsigns    = drill.Course{Skill: drill.Listen, Material: drill.Prosigns}
	listenWords       = drill.Course{Skill: drill.Listen, Material: drill.Words}
	listenCallsigns   = drill.Course{Skill: drill.Listen, Material: drill.Callsigns}
	listenMyCalls     = drill.Course{Skill: drill.Listen, Material: drill.MyCalls}
	listenQCodes      = drill.Course{Skill: drill.Listen, Material: drill.QCodes}
	listenPhrases     = drill.Course{Skill: drill.Listen, Material: drill.Phrases}
	readCharacters    = drill.Course{Skill: drill.Read, Material: drill.Characters}
	flashCharacters   = drill.Course{Skill: drill.Flash, Material: drill.Characters}
	flashGroups       = drill.Course{Skill: drill.Flash, Material: drill.Groups}
	flashProsigns     = drill.Course{Skill: drill.Flash, Material: drill.Prosigns}
	flashWords        = drill.Course{Skill: drill.Flash, Material: drill.Words}
	flashCallsigns    = drill.Course{Skill: drill.Flash, Material: drill.Callsigns}
	sendCharacters    = drill.Course{Skill: drill.Send, Material: drill.Characters}
	sendGroups        = drill.Course{Skill: drill.Send, Material: drill.Groups}
	sendProsigns      = drill.Course{Skill: drill.Send, Material: drill.Prosigns}
	sendWords         = drill.Course{Skill: drill.Send, Material: drill.Words}
	sendCallsigns     = drill.Course{Skill: drill.Send, Material: drill.Callsigns}
	sendQCodes        = drill.Course{Skill: drill.Send, Material: drill.QCodes}
	sendPhrases       = drill.Course{Skill: drill.Send, Material: drill.Phrases}
	sendAbbreviations = drill.Course{Skill: drill.Send, Material: drill.Abbreviations}
)

// flashWholeItems holds the courses of Flash that send whole items, each with
// the Flash Characters level that opens it.
var flashWholeItems = []struct {
	level  int
	course drill.Course
}{{8, flashWords}, {24, flashCallsigns}}

var (
	ar = string(code.AR)
	sk = string(code.SK)
)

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
	noises  []float64 // SetNoise calls in order
	pending time.Duration
}

func (f *fakeSound) SetTone(frequency, volume float64) error {
	f.tones = append(f.tones, [2]float64{frequency, volume})
	return f.toneErr
}

func (f *fakeSound) SetNoise(level float64) error {
	f.noises = append(f.noises, level)
	return nil
}

func (f *fakeSound) SetKey(down bool) { f.keys = append(f.keys, down) }

func (f *fakeSound) SetKeyer(k audio.Keyer) { f.keyer = k }

func (f *fakeSound) Play(spans []timing.Span, delay time.Duration) <-chan struct{} {
	f.plays = append(f.plays, play{spans, delay})
	return make(chan struct{})
}

func (f *fakeSound) Stop() { f.stops++ }

func (f *fakeSound) Pending() time.Duration { return f.pending }

// noise returns the level of the hiss that plays now.
func (f *fakeSound) noise() float64 {
	if len(f.noises) == 0 {
		return 0
	}
	return f.noises[len(f.noises)-1]
}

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

// scheduled is a message the drill set a timer for, and when it falls due.
type scheduled struct {
	due time.Time
	msg tea.Msg
}

// fakeStore records the changes it is asked to keep.
type fakeStore struct {
	answers  []drill.Answered
	sitting  *store.Sitting
	at       time.Time
	settings []store.Settings
	cleared  []drill.Course
	resets   int
	sittings []store.SittingTotal
	chars    map[drill.Course][]store.CharAnswer
	err      error
}

func (f *fakeStore) Save(s *store.Sitting, a drill.Answered, _ keyer.Profile, at time.Time) error {
	f.sitting, f.at = s, at
	f.answers = append(f.answers, a)
	return f.err
}

func (f *fakeStore) Clear(courses ...drill.Course) error {
	f.cleared = append(f.cleared, courses...)
	return f.err
}

func (f *fakeStore) ClearAll() error {
	f.resets++
	return f.err
}

func (f *fakeStore) SaveSettings(s store.Settings) error {
	f.settings = append(f.settings, s)
	return f.err
}

func (f *fakeStore) Sittings() ([]store.SittingTotal, error) { return f.sittings, f.err }

func (f *fakeStore) CharAnswers(c drill.Course) ([]store.CharAnswer, error) { return f.chars[c], f.err }

type harness struct {
	t      *testing.T
	app    App
	sound  *fakeSound
	now    time.Time
	store  *fakeStore
	cfg    *Config
	ticks  []scheduled
	output *fakeOutput
	lines  []string // what the app wrote for a screen reader
}

func newHarness(t *testing.T, progress *store.Progress) *harness {
	t.Helper()
	h := &harness{t: t, sound: &fakeSound{}, store: &fakeStore{}, output: &fakeOutput{latency: testLatency}, now: testutil.T0}
	if progress == nil {
		progress = store.NewProgress()
	}
	h.cfg = &Config{
		Sound:    h.sound,
		Output:   h.output,
		Settings: straightKeySettings(),
		Saved:    straightKeySettings(),
		releases: true,
		Progress: progress,
		Store:    h.store,
		Rand:     testutil.Rand(1, 2),
		Now:      func() time.Time { return h.now },
	}
	h.app = New(h.cfg)
	t.Cleanup(func() { usePalette(darkPalette) })
	real := tick
	testutil.Swap(t, &tick, func(after time.Duration, msg tea.Msg) tea.Cmd {
		h.ticks = append(h.ticks, scheduled{h.now.Add(after), msg})
		return real(after, msg)
	})
	return h
}

// newSpokenHarness starts the app in the screen reader mode, on the tap paddle.
func newSpokenHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, nil)
	h.useKeyer(keyer.Tap)
	h.cfg.Say = func(line string) {
		assert.Regexp(t, `^[A-Z0-9][ -~]*[.?!]$`, line, "a line is whole sentences in plain characters")
		h.lines = append(h.lines, line)
	}
	h.app = New(h.cfg)
	h.app.Init()
	return h
}

// said delivers msg and returns the line the app wrote for it, or "".
func (h *harness) said(msg tea.Msg) string {
	h.t.Helper()
	before := len(h.lines)
	h.send(msg)
	require.LessOrEqual(h.t, len(h.lines), before+1, "one message writes one line")
	return strings.Join(h.lines[before:], "\n")
}

// saidFor presses key and returns the line the app wrote for it, or "".
func (h *harness) saidFor(key string) string {
	h.t.Helper()
	return h.said(keyMsg(key))
}

// start sets c's material on its menu row, presses the row's key, delivers
// the first prompt or introduction, and returns the drill. It forgets the
// sidetone calls made on the way.
func (h *harness) start(c drill.Course) *drillScreen {
	h.t.Helper()
	*h.cfg.Settings.Materials.For(c.Skill) = c.Material
	h.press(rowKey(h.t, c.Skill))
	h.advance()
	d := current[*drillScreen](h)
	require.Equal(h.t, c.Material, d.course.Material)
	h.sound.keys = nil
	return d
}

// openOverview opens the progress pages from the menu and delivers the
// sittings the store returns.
func (h *harness) openOverview() *overview {
	h.t.Helper()
	h.press("p")
	o := current[*overview](h)
	h.send(o.init()())
	return o
}

// openCourse opens the course at row of the progress pages' list and delivers
// the answers the store returns.
func (h *harness) openCourse(row int) *courseScreen {
	h.t.Helper()
	h.openOverview()
	h.press("right")
	for range row {
		h.press("down")
	}
	h.press("enter")
	s := current[*courseScreen](h)
	h.send(s.init()())
	return s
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

func (h *harness) send(msg tea.Msg) tea.Cmd {
	h.t.Helper()
	model, cmd := h.app.Update(msg)
	h.app = model.(App)
	return cmd
}

func (h *harness) press(key string) tea.Cmd {
	h.t.Helper()
	return h.send(keyMsg(key))
}

// resize has the terminal report a window of width by height.
func (h *harness) resize(width, height int) {
	h.t.Helper()
	h.send(tea.WindowSizeMsg{Width: width, Height: height})
}

// smallWindows are windows that get the compact layout: the smallest, one between
// the layouts, and the full layout's less a column or a row.
var smallWindows = [][2]int{{minWidth, minHeight}, {60, 20}, {fullWidth - 1, fullHeight}, {fullWidth, fullHeight - 1}}

// fits checks that the screen fills its window and passes none of its edges.
func (h *harness) fits(what string) {
	h.t.Helper()
	width, height := lipgloss.Size(h.view())
	assert.Equal(h.t, [2]int{h.cfg.width, h.cfg.height}, [2]int{width, height}, "%s\n%s", what, h.view())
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

func (h *harness) typeText(text string) {
	h.t.Helper()
	for _, r := range text {
		if r == ' ' {
			h.press("space")
			continue
		}
		h.press(string(r))
	}
}

// ended delivers the end of the group's playback.
func (h *harness) ended() {
	h.t.Helper()
	h.send(endedMsg{current[*drillScreen](h).token})
}

func (h *harness) release(key string) {
	h.t.Helper()
	h.send(tea.KeyReleaseMsg(keyMsg(key)))
}

// keyStraight keys pattern on the straight key at 20 WPM with exact timing,
// then lets the decoder's end of character pass and delivers the flush.
func (h *harness) keyStraight(pattern string) {
	h.t.Helper()
	h.keyStraightAt(pattern, 60*ms)
}

// keyStraightAt keys pattern with exact timing for a dit of dit.
func (h *harness) keyStraightAt(pattern string, dit time.Duration) {
	h.t.Helper()
	h.keyPattern(pattern, dit)
	end, ok := current[*drillScreen](h).keys.keying.Deadline()
	require.True(h.t, ok)
	h.now = end
	h.send(flushMsg{current[*drillScreen](h).token})
}

// keyItem keys text on the straight key with exact timing at dit,
// timing.CharGapDits dits apart from one character to the next and
// timing.WordGapDits across a space, and leaves the clock at the end of the
// last mark.
func (h *harness) keyItem(text string, dit time.Duration) {
	h.t.Helper()
	gap := time.Duration(0)
	for _, r := range text {
		if r == ' ' {
			gap = timing.WordGapDits
			continue
		}
		sym, ok := code.Character(r)
		require.True(h.t, ok, "no pattern for %q", r)
		h.now = h.now.Add(gap * dit)
		h.keyPattern(sym.Pattern, dit)
		gap = timing.CharGapDits
	}
}

func (h *harness) keyPattern(pattern string, dit time.Duration) {
	h.t.Helper()
	for j, e := range pattern {
		if j > 0 {
			h.now = h.now.Add(dit)
		}
		h.press("space")
		length := dit
		if e == '-' {
			length = 3 * dit
		}
		h.now = h.now.Add(length)
		h.release("space")
	}
}

// endItem delivers the last item check the drill scheduled, at the time it
// falls due or now if that has passed, after checking that it falls at the
// end of the item's last character. It returns the drill's command.
func (h *harness) endItem() tea.Cmd {
	h.t.Helper()
	d := current[*drillScreen](h)
	msg, due, ok := lastTick[itemCheckMsg](h)
	require.True(h.t, ok, "the drill scheduled no item check")
	end, ok := d.keys.keying.Deadline()
	require.True(h.t, ok)
	require.Equal(h.t, end, due, "the check falls at the end of the last character")
	require.Equal(h.t, itemCheckMsg{d.token, d.keys.keying.MarkCount()}, msg)
	if due.After(h.now) {
		h.now = due
	}
	return h.send(msg)
}

// runPaddle stands in for the synthesizer: it asks the keyer for elements
// until it has none, delivers each as the drill's elementMsg at its start
// time, and returns the elements.
func (h *harness) runPaddle(p keyer.Paddle) string {
	h.t.Helper()
	var sent strings.Builder
	for {
		mark, space, ok := h.sound.keyer.Next()
		if !ok {
			return sent.String()
		}
		e := <-p.Sent()
		sent.WriteByte(byte(e))
		h.send(elementMsg{p, e})
		h.now = h.now.Add(mark + space)
	}
}

// nextItem waits out enterGuard and presses Enter to leave a Send item's
// feedback.
func (h *harness) nextItem() {
	h.t.Helper()
	h.now = h.now.Add(enterGuard)
	h.press("enter")
}

// selectRow moves the cursor to the row labeled label.
func (h *harness) selectRow(label string) {
	h.t.Helper()
	for range settingRows {
		s := current[*settingsScreen](h)
		if settingRows[s.selected].label == label {
			return
		}
		h.press("down")
	}
	require.FailNow(h.t, "no settings row "+label)
}

// selectReset moves the cursor to the reset row labeled label.
func (h *harness) selectReset(label string) {
	h.t.Helper()
	for range resetRows {
		if resetRows[current[*resetsScreen](h).selected].label == label {
			return
		}
		h.press("down")
	}
	require.FailNow(h.t, "no reset row "+label)
}

// drawn returns the text of s.
func drawn(s screen) string {
	text, _ := s.view()
	return text
}

// lineAt returns the number of the screen's line that starts with text, or -1.
func lineAt(h *harness, text string) int {
	return slices.IndexFunc(strings.Split(h.view(), "\n"), func(line string) bool { return strings.HasPrefix(line, text) })
}

// lastLine returns the bottom line of the screen on view, its help line.
func (h *harness) lastLine() string {
	lines := strings.Split(h.view(), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// seen returns progress whose characters courses have stats for their unlocked
// characters, so drills skip the introductions.
func seen(level int, skills ...drill.Skill) *store.Progress {
	courses := make([]drill.Course, len(skills))
	for i, skill := range skills {
		courses[i] = drill.Course{Skill: skill, Material: drill.Characters}
	}
	return seenCourses(level, courses...)
}

// seenCourses returns progress with each course at level and an answer for
// each of its characters.
func seenCourses(level int, courses ...drill.Course) *store.Progress {
	f := store.NewProgress()
	for _, c := range courses {
		r := storetest.Record(f, c)
		r.Standing.Level = level
		answer(r)
	}
	return f
}

// seenWords returns progress with the Listen character and words courses at
// level 8, every unlocked character answered in both.
func seenWords() *store.Progress { return seenCourses(8, listenCharacters, listenWords) }

// answer gives r an answer for each character unlocked, except those in
// unseen.
func answer(r *drill.Record, unseen ...rune) {
	for _, ch := range r.Standing.Characters() {
		if !slices.Contains(unseen, ch) {
			r.Stats[ch] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}
		}
	}
}

// prosigns returns progress whose prosigns course in skill is at level, with
// every prosign there answered unless listed in unseen.
func prosigns(skill drill.Skill, level int, unseen ...rune) *store.Progress {
	c := drill.Course{Skill: skill, Material: drill.Prosigns}
	f := seenCourses(level, c)
	for _, ch := range unseen {
		delete(f.Courses[c].Stats, ch)
	}
	return f
}

// vocabularyProgress returns progress with the skill's characters at level
// 26, where both vocabulary courses open, and c at its start level with
// every character seen.
func vocabularyProgress(c drill.Course) *store.Progress {
	f := seenCourses(26, drill.Course{Skill: c.Skill, Material: drill.Characters})
	answer(storetest.Record(f, c))
	return f
}

// straightKeySettings returns the default settings with the straight key,
// whose timing a test sets with the presses and releases it sends.
func straightKeySettings() store.Settings {
	s := store.DefaultSettings()
	s.Keyer = keyer.Straight
	return s
}

// sitting returns a five-minute sitting of 50 answers in c, 40 of them right,
// at level 2.
func sitting(c drill.Course, started time.Time) store.SittingTotal {
	return store.SittingTotal{Course: c, Started: started, Answers: 50, Right: 40, Level: 2, Last: 2, Next: 2, Practiced: 5 * time.Minute}
}

// everyCourse returns a sitting in each course the menu offers.
func everyCourse(h *harness) []store.SittingTotal {
	var out []store.SittingTotal
	for _, item := range menuItems {
		for _, c := range item.materials {
			out = append(out, sitting(drill.Course{Skill: item.skill, Material: c.material}, h.now.AddDate(0, 0, -123)))
		}
	}
	return out
}

func withCallsigns(own string, contacts ...string) store.Settings {
	s := straightKeySettings()
	s.Callsign, s.Contacts = own, contacts
	return s
}

// rowKey returns the key that opens k's menu row.
func rowKey(t *testing.T, skill drill.Skill) string {
	t.Helper()
	i := slices.IndexFunc(menuItems, func(item menuItem) bool { return item.skill == skill })
	require.GreaterOrEqual(t, i, 0, "no menu row for %s", skill)
	return menuItems[i].key
}

// openSettings opens the settings screen and records each save.
func openSettings(t *testing.T, progress *store.Progress) (*harness, *[]store.Settings) {
	t.Helper()
	h := newHarness(t, progress)
	h.press("o")
	current[*settingsScreen](h)
	return h, &h.store.settings
}

// openResets opens the reset screen from the settings.
func openResets(t *testing.T, progress *store.Progress) *harness {
	t.Helper()
	h, _ := openSettings(t, progress)
	h.selectRow("Reset progress")
	h.press("enter")
	current[*resetsScreen](h)
	return h
}

func startSendWords(t *testing.T) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	d := h.start(sendWords)
	require.Equal(t, phasePrompt, d.phase)
	return h, d
}

// startItem starts c on progress, trying seeds until the first item is
// want, or any item when want is "".
func startItem(t *testing.T, progress func() *store.Progress, c drill.Course, want string) (*harness, *drillScreen) {
	t.Helper()
	for seed := range uint64(100) {
		h := newHarness(t, progress())
		h.cfg.Rand = testutil.Rand(seed, 2)
		d := h.start(c)
		require.Equal(t, phasePrompt, d.phase)
		if want == "" || d.prompt.Word().Text() == want {
			return h, d
		}
	}
	require.FailNow(t, "no seed draws "+want)
	return nil, nil
}

// startPhrase starts phrases in c with every character unlocked and met, at
// the first seed whose first phrase has the meaning want.
func startPhrase(t *testing.T, c drill.Course, want string) (*harness, *drillScreen) {
	t.Helper()
	for seed := range uint64(1000) {
		h := newHarness(t, seenCourses(42, c))
		h.cfg.Rand = testutil.Rand(seed, 2)
		if d := h.start(c); d.prompt.Meaning == want {
			return h, d
		}
	}
	require.FailNow(t, "no seed draws "+want)
	return nil, nil
}

// phraseRunes returns the text keyItem keys for words.
func phraseRunes(words []code.Word) string {
	texts := make([]string, len(words))
	for i, w := range words {
		texts[i] = w.Text()
	}
	return strings.Join(texts, " ")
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

// wrongPattern returns a pattern that keys a character other than the one
// with pattern.
func wrongPattern(pattern string) string {
	if pattern == "--" {
		return "-.-"
	}
	return "--"
}

// keyedOf returns what a straight key Keying at 20 WPM with rhythm r reads
// from marks, keyed as one item. The keying classifies each mark from its
// length and leaves the mark's Element unread.
func keyedOf(t *testing.T, r keyer.Rhythm, marks ...keyer.Mark) keyer.Keyed {
	t.Helper()
	p := keyer.Profile{keyer.Straight: {Rhythm: r}}
	k, err := keyer.NewKeying(keyer.Straight, timingtest.Durations(t, timing.Speed{WPM: 20}), p, keyer.ReadItems)
	require.NoError(t, err)
	for _, m := range marks {
		k.Down(m.Start)
		k.Up(m.Start.Add(m.Length))
	}
	return k.Item()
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

// lampEdges returns the lamp edges scheduled since from, in order.
func lampEdges(h *harness, from int) []scheduled {
	var out []scheduled
	for _, s := range h.ticks[from:] {
		if _, ok := s.msg.(lampMsg); ok {
			out = append(out, s)
		}
	}
	return out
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

// panelBox returns the drill panel's lines, border included.
func panelBox(t *testing.T, view string) []string {
	t.Helper()
	var box []string
	for line := range strings.SplitSeq(ansi.Strip(view), "\n") {
		if strings.Contains(line, "╭") || len(box) > 0 {
			box = append(box, strings.TrimSpace(line))
		}
		if strings.Contains(line, "╰") {
			break
		}
	}
	require.NotEmpty(t, box)
	return box
}

// lineOf returns the index of the first line of box holding text.
func lineOf(t *testing.T, box []string, text string) int {
	t.Helper()
	for i, line := range box {
		if strings.Contains(line, text) {
			return i
		}
	}
	require.FailNow(t, "no line holds "+text)
	return 0
}

// rowColumn returns where the panel line holding label starts its text.
func rowColumn(t *testing.T, box []string, label string) int {
	t.Helper()
	for _, line := range box {
		if i := strings.Index(line, label); i >= 0 {
			return i
		}
	}
	require.FailNow(t, "no line holds "+label)
	return 0
}

// trimRight drops the spaces each line of s ends with.
func trimRight(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
