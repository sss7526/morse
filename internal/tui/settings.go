package tui

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/store"
)

var settingRows = []settingRow{
	{label: "Character speed", value: func(c *Config) string { return fmt.Sprintf("%g WPM", c.Settings.WPM) }, adjust: stepWPM},
	{label: "Farnsworth speed", value: farnsworthValue, adjust: stepFWPM},
	{label: "Send speed", value: sendSpeedValue, adjust: stepSendWPM},
	{label: "Flash speed", value: func(c *Config) string { return fmt.Sprintf("%g WPM", c.Settings.FlashWPM) }, adjust: stepFlashWPM, sight: true},
	{label: "Tone", value: func(c *Config) string { return fmt.Sprintf("%g Hz", c.Settings.Tone) }, adjust: stepTone, play: (*settingsScreen).playTone},
	{label: "Volume", value: func(c *Config) string { return fmt.Sprintf("%.0f%%", c.Settings.Volume*100) }, adjust: stepVolume, play: (*settingsScreen).playTone},
	{label: "Noise", value: func(c *Config) string { return noiseText(c.Settings.Noise) }, adjust: stepNoise, play: (*settingsScreen).playNoise},
	{label: "Answers per session", value: func(c *Config) string { return fmt.Sprint(c.Settings.Session) }, adjust: stepSession},
	{label: "Pause after correct", value: func(c *Config) string { return fmt.Sprintf("%.1f s", c.Settings.Pause().Seconds()) }, adjust: stepPause},
	{label: "Time to answer", value: answerTimeValue, adjust: stepAnswerTime, sample: (*settingsScreen).ownTime, spoken: spokenAnswerTime},
	{label: "Colors", value: func(c *Config) string { return c.Settings.Colors.Label() }, adjust: stepColors, sample: func(*settingsScreen) string { return colorSample() }, sight: true},
	{label: "Screen reader", value: screenReaderValue, adjust: toggleScreenReader},
	{label: "Keyer", value: keyerValue, adjust: stepKeyer},
	keyRow("Straight key", func(s *store.Settings) *string { return &s.StraightKey }),
	keyRow("Dit paddle", func(s *store.Settings) *string { return &s.DitKey }),
	keyRow("Dah paddle", func(s *store.Settings) *string { return &s.DahKey }),
	{label: "Callsigns", value: callsValue, enter: "edit", spoken: spokenCalls, open: func(s *settingsScreen) screen { return newCalls(s) }},
	{label: "Check for updates", value: updateCheckValue, adjust: toggleUpdateCheck},
	{label: "Reset progress", value: func(*Config) string { return "" }, enter: "open", open: func(s *settingsScreen) screen { return newResets(s) }},
}

// spokenSettings holds the rows that serve a learner who sees no screens.
var spokenSettings = slices.DeleteFunc(slices.Clone(settingRows), func(r settingRow) bool { return r.sight })

// The settings screen's steps, within the bounds store gives.
const (
	sessionStep = 5
	pauseStep   = 100 // milliseconds
	toneStep    = 10
	volumeSteps = 20 // 5% each
	noiseSteps  = 4  // 25% each
)

// The settings screen's noise sample plays the hiss for noiseSample, with a tone
// in it after noiseLead, or later while a screen reader names the key.
const (
	noiseSample = 1500 * time.Millisecond
	noiseLead   = 500 * time.Millisecond
)

// noiseOverMsg ends the noise sample that carries the screen's current token.
type noiseOverMsg struct{ token int }

// listenTimeMsg brings the learner's median response time in Listen Characters.
type listenTimeMsg struct{ median time.Duration }

type settingsScreen struct {
	cfg      *Config
	menu     *menu // the menu to return to
	selected int
	binding  bool // the next key press sets the selected row's binding
	notice   string
	token    int // counts the noise samples
	// listenTime is the learner's median response time in Listen Characters, or
	// 0 before the store gives one.
	listenTime time.Duration
}

func newSettings(m *menu) *settingsScreen {
	return &settingsScreen{cfg: m.cfg, menu: m}
}

func (s *settingsScreen) init() tea.Cmd {
	s.cfg.say("Settings", s.spokenRow(), s.notice)
	db := s.cfg.Store
	if db == nil {
		return nil
	}
	return func() tea.Msg {
		// The time only helps the learner choose, so an error leaves it out.
		answers, _ := db.CharAnswers(drill.Course{Skill: drill.Listen, Material: drill.Characters})
		return listenTimeMsg{stats.Response(answers)}
	}
}

func (s *settingsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	if over, ok := msg.(noiseOverMsg); ok && over.token == s.token {
		s.setNoise(0)
	}
	if own, ok := msg.(listenTimeMsg); ok {
		s.listenTime = own.median
	}
	press, ok := msg.(tea.KeyPressMsg)
	if !ok || repeats(press, upKey, downKey, settingsKeys.previous, settingsKeys.next) {
		return s, nil
	}
	items := s.items()
	row := items[s.selected]
	switch {
	case s.binding && press.IsRepeat:
		return s, nil
	case s.binding:
		s.binding = false
		if key.Matches(press, settingsKeys.cancel) {
			s.notice = ""
			s.cfg.say("Canceled", s.spokenRow())
			return s, nil
		}
		name := press.String()
		if msg := bindingConflict(s.cfg.Settings, row, name); msg != "" {
			s.notice = msg
			s.cfg.say(msg, "Enter asks again")
			return s, nil
		}
		s.notice, _ = s.cfg.change(func(st *store.Settings) { *row.bind(st) = name })
		s.cfg.say(s.spokenRow(), s.notice)
		return s, nil
	}

	s.notice = ""
	if s.cfg.speaks() {
		s.quiet()
	}
	switch {
	case key.Matches(press, settingsKeys.back):
		s.quiet()
		return s.menu, nil
	case key.Matches(press, upKey):
		s.selected = (s.selected + len(items) - 1) % len(items)
		s.cfg.say(s.spokenRow())
	case key.Matches(press, downKey):
		s.selected = (s.selected + 1) % len(items)
		s.cfg.say(s.spokenRow())
	case key.Matches(press, settingsKeys.previous):
		return s, s.adjust(row, -1)
	case key.Matches(press, settingsKeys.next):
		return s, s.adjust(row, 1)
	case key.Matches(press, settingsKeys.choose):
		switch {
		case row.bind != nil:
			s.binding = true
			s.cfg.say(s.status())
		case row.play != nil && s.cfg.speaks() && s.cfg.Sound == nil:
			s.cfg.say(s.cfg.noAudio())
		case row.play != nil && s.cfg.speaks():
			return s, row.play(s)
		case row.open != nil:
			s.quiet()
			return row.open(s), nil
		}
	}
	return s, nil
}

// items returns the rows of the list.
func (s *settingsScreen) items() []settingRow {
	if s.cfg.speaks() {
		return spokenSettings
	}
	return settingRows
}

// spokenRow says the selected row.
func (s *settingsScreen) spokenRow() string {
	row := s.items()[s.selected]
	text := row.label
	if value := row.said(s.cfg); value != "" {
		text += ", " + value
	}
	if row.play != nil && s.cfg.Sound != nil {
		text += ". Enter plays a sample"
	}
	if row.sample != nil {
		if sample := row.sample(s); sample != "" {
			text += ". " + strings.ReplaceAll(ansi.Strip(sample), " s ", " seconds ")
		}
	}
	return text
}

// adjust steps row's setting in direction dir, on a row that steps. A change
// of noise plays a sample, which the command it returns ends. While the app
// speaks the new value, Enter plays the sample instead.
func (s *settingsScreen) adjust(row settingRow, dir int) tea.Cmd {
	if row.adjust == nil {
		return nil
	}
	before := s.cfg.Settings
	s.notice, _ = s.cfg.change(func(st *store.Settings) { row.adjust(st, dir) })
	s.cfg.say(row.said(s.cfg))
	if after := s.cfg.Settings; after.WPM != before.WPM && before.Speed().Farnsworth() && !after.Speed().Farnsworth() {
		s.cfg.say("Farnsworth speed, off")
	}
	s.cfg.say(s.notice)
	if s.cfg.Settings.Noise == before.Noise || s.cfg.speaks() {
		return nil
	}
	return s.playNoise()
}

func (s *settingsScreen) playTone() tea.Cmd {
	s.cfg.sound().Play(toneSample, s.cfg.lead())
	return nil
}

// playNoise plays the hiss with a tone in it. The command it returns ends the
// hiss.
func (s *settingsScreen) playNoise() tea.Cmd {
	s.cfg.sound().Stop()
	s.setNoise(s.cfg.Settings.Noise)
	s.cfg.sound().Play(toneSample, max(noiseLead, s.cfg.lead()))
	s.token++
	return tick(noiseSample, noiseOverMsg{s.token})
}

// quiet ends the samples as the screen closes, with any tone still to come.
func (s *settingsScreen) quiet() {
	s.cfg.sound().Stop()
	s.setNoise(0)
}

// setNoise plays the hiss at level, or ends it at 0.
func (s *settingsScreen) setNoise(level float64) {
	if err := s.cfg.sound().SetNoise(level); err != nil {
		s.notice = err.Error()
	}
}

// ownTime tells the learner how fast they answer, for them to choose a time to
// answer by, or nothing before their first timed answer.
func (s *settingsScreen) ownTime() string {
	if s.listenTime == 0 {
		return ""
	}
	return dimStyle.Render(fmt.Sprintf("You answer in %.1f s in Listen", s.listenTime.Seconds()))
}

func (s *settingsScreen) view() (string, *tea.Cursor) {
	heading, list, help := titleStyle.Render("Settings"), s.rows(), helpLine(s.cfg.columns(), s.help()...)
	if s.cfg.compact() {
		return s.cfg.compactList(heading, list, s.selected, s.compactStatus(list[s.selected]), help)
	}
	rows := []string{heading}
	// In a window of fullHeight the list needs this line too.
	if s.cfg.height > fullHeight {
		rows = append(rows, "")
	}
	at := 0
	for i := range list {
		if i == s.selected {
			at = len(rows)
		}
		rows = append(rows, list[i])
	}
	rows = append(rows, "", statusBlock(s.status()), help)
	return lipgloss.JoinVertical(lipgloss.Left, rows...), cursorAt(at)
}

// rows draws the line of each setting.
func (s *settingsScreen) rows() []string {
	width := 0
	for _, r := range settingRows {
		width = max(width, lipgloss.Width(r.label))
	}
	rows := make([]string, len(settingRows))
	for i, r := range settingRows {
		cursor := "  "
		if i == s.selected {
			cursor = titleStyle.Render("> ")
		}
		rows[i] = cursor + lipgloss.PlaceHorizontal(width, lipgloss.Left, r.label) + "  " + r.value(s.cfg)
	}
	return rows
}

// status is the text under the list: the question while a key press is
// awaited, the last notice, or the selected row's sample.
func (s *settingsScreen) status() string {
	if s.binding {
		label := strings.ToLower(s.items()[s.selected].label)
		return keyStyle.Render(fmt.Sprintf("Press the new key for %s. Esc cancels.", label))
	}
	if sample := settingRows[s.selected].sample; sample != nil && s.notice == "" {
		return sample(s)
	}
	return keyStyle.Render(s.notice)
}

// compactStatus is the status in the compact layout, under the whole value of
// the selected setting when its row is cut.
func (s *settingsScreen) compactStatus(row string) string {
	status := s.status()
	if s.binding || s.notice != "" || lipgloss.Width(row) <= s.cfg.columns() {
		return status
	}
	return settingRows[s.selected].value(s.cfg) + "\n" + status
}

// help returns the bindings the selected row takes, or none while the
// question waits, which names its own keys.
func (s *settingsScreen) help() []key.Binding {
	if s.binding {
		return nil
	}
	row := s.items()[s.selected]
	change, choose := settingsKeys.previous, settingsKeys.choose
	change.SetEnabled(row.adjust != nil)
	choose.SetEnabled(row.enter != "")
	choose.SetHelp("Enter", row.enter)
	if row.play != nil && s.cfg.speaks() && s.cfg.Sound != nil {
		choose.SetEnabled(true)
		choose.SetHelp("Enter", "play a sample")
	}
	return []key.Binding{upKey, change, choose, settingsKeys.back}
}

// settingRow is one line of the settings screen. A row with adjust changes
// by steps on left and right. On Enter, a row with bind takes the next key
// pressed, and a row with open opens another screen.
type settingRow struct {
	label  string
	value  func(*Config) string
	adjust func(s *store.Settings, dir int)
	bind   func(s *store.Settings) *string
	open   func(*settingsScreen) screen
	// play plays a sample of the value on Enter while the app speaks.
	play   func(*settingsScreen) tea.Cmd
	sample func(*settingsScreen) string // what shows under the list while the row is selected
	enter  string                       // what Enter does on the row, for the help line
	// spoken says the value to a screen reader where value does not serve.
	spoken func(*Config) string
	sight  bool // the row serves only learners who see the screens
}

// said returns the row's value as a screen reader should say it.
func (r settingRow) said(c *Config) string {
	if r.spoken != nil {
		return r.spoken(c)
	}
	value := ansi.Strip(r.value(c))
	if seconds, ok := strings.CutSuffix(value, " s"); ok {
		return seconds + " seconds"
	}
	return strings.NewReplacer("  (", ", ", ")", "").Replace(value)
}

// keyRow is the row of the key binding that bind points to.
func keyRow(label string, bind func(*store.Settings) *string) settingRow {
	return settingRow{label: label, value: func(c *Config) string { return keyName(*bind(&c.Settings)) }, enter: "rebind", bind: bind}
}

func stepWPM(s *store.Settings, dir int) {
	s.WPM = clamp(math.Round(s.WPM)+float64(dir), store.MinWPM, store.MaxWPM)
	if !s.Speed().Farnsworth() {
		s.FWPM = 0
	}
}

func farnsworthValue(c *Config) string {
	s := c.Settings
	if !s.Speed().Farnsworth() {
		return "off"
	}
	return fmt.Sprintf("%g WPM", s.FWPM)
}

// stepFWPM moves through off and store.MinWPM up to one below the character
// speed.
func stepFWPM(s *store.Settings, dir int) {
	f := math.Round(s.FWPM)
	switch {
	case dir > 0 && f < store.MinWPM:
		f = store.MinWPM
	case dir > 0:
		f++
	case f <= store.MinWPM:
		f = 0
	default:
		f--
	}
	if f < s.WPM {
		s.FWPM = f
	}
}

func sendSpeedValue(c *Config) string {
	if c.Settings.SendWPM == 0 {
		return "same as character speed"
	}
	return fmt.Sprintf("%g WPM", c.Settings.SendWPM)
}

// stepSendWPM steps from the character speed while the Send speed follows it,
// and has it follow again on reaching that speed.
func stepSendWPM(s *store.Settings, dir int) {
	from := s.SendWPM
	if from == 0 {
		from = s.WPM
	}
	s.SendWPM = clamp(math.Round(from)+float64(dir), store.MinWPM, store.MaxWPM)
	if s.SendWPM == math.Round(s.WPM) {
		s.SendWPM = 0
	}
}

func stepFlashWPM(s *store.Settings, dir int) {
	s.FlashWPM = clamp(math.Round(s.FlashWPM)+float64(dir), store.MinFlashWPM, store.MaxFlashWPM)
}

func stepTone(s *store.Settings, dir int) {
	s.Tone = clamp(math.Round(s.Tone/toneStep+float64(dir))*toneStep, store.MinTone, store.MaxTone)
}

func stepVolume(s *store.Settings, dir int) {
	s.Volume = clamp(math.Round(s.Volume*volumeSteps+float64(dir))/volumeSteps, 0, store.MaxVolume)
}

// noiseText shows a noise level against the tone's.
func noiseText(level float64) string {
	if level == 0 {
		return "off"
	}
	return fmt.Sprintf("%.0f%%", level*100)
}

func stepNoise(s *store.Settings, dir int) {
	s.Noise = clamp(math.Round(s.Noise*noiseSteps+float64(dir))/noiseSteps, 0, store.MaxNoise)
}

func stepSession(s *store.Settings, dir int) {
	s.Session = clamp(snap(s.Session, sessionStep, dir), store.MinSession, store.MaxSession)
}

func stepPause(s *store.Settings, dir int) {
	s.PauseMS = clamp(snap(s.PauseMS, pauseStep, dir), 0, int(store.MaxPause.Milliseconds()))
}

func answerTimeValue(c *Config) string {
	limit := c.Settings.AnswerTime()
	if limit == 0 {
		return "off"
	}
	return fmt.Sprintf("%g s", limit.Seconds())
}

func spokenAnswerTime(c *Config) string {
	if limit := c.Settings.AnswerTime(); limit > 0 {
		return spokenSeconds(limit)
	}
	return answerTimeValue(c)
}

// stepAnswerTime takes the next time of store.AnswerTimes, which grow shorter
// after none. A flag can set a time between two of them.
func stepAnswerTime(s *store.Settings, dir int) {
	now, limits := s.AnswerTime(), store.AnswerTimes[1:]
	next := now
	if dir > 0 {
		if i := slices.IndexFunc(limits, func(d time.Duration) bool { return now == 0 || d < now }); i >= 0 {
			next = limits[i]
		}
	} else if now != 0 {
		next = 0
		for _, d := range limits {
			if d > now {
				next = d
			}
		}
	}
	s.AnswerMS = int(next.Milliseconds())
}

func stepColors(s *store.Settings, dir int) { s.Colors = cycle(store.ColorModes, s.Colors, dir) }

// colorSample names each use of a color in that color.
func colorSample() string {
	return strings.Join([]string{titleStyle.Render("heading"), goodStyle.Render("right"), wrongStyle.Render("wrong"), dimStyle.Render("hint")}, "   ")
}

func keyerValue(c *Config) string {
	k := c.Settings.Keyer
	if k != c.keyer() {
		return k.Label() + dimStyle.Render("  (tap paddle in this terminal)")
	}
	return k.Label()
}

func stepKeyer(s *store.Settings, dir int) { s.Keyer = cycle(keyer.Kinds, s.Keyer, dir) }

// callsValue summarizes the callsigns on the settings screen.
func callsValue(c *Config) string { return callsSummary(c.Settings.Calls()) }

// spokenCalls is callsValue with the own callsign spelled.
func spokenCalls(c *Config) string {
	calls := c.Settings.Calls()
	calls.Own = spell(calls.Own)
	return callsSummary(calls)
}

// screenReaderValue shows the setting, and when it takes effect where this run
// differs from it.
func screenReaderValue(c *Config) string {
	switch on := c.Settings.ScreenReader; {
	case on && !c.speaks():
		return "on from the next start"
	case on:
		return "on"
	case c.SayAlways:
		return "off, but the ACCESSIBLE variable turns the mode on"
	case c.speaks():
		return "off after this run"
	}
	return "off"
}

func toggleScreenReader(s *store.Settings, _ int) { s.ScreenReader = !s.ScreenReader }

func updateCheckValue(c *Config) string {
	if c.Settings.UpdateCheck {
		return "on"
	}
	return "off"
}

func toggleUpdateCheck(s *store.Settings, _ int) { s.UpdateCheck = !s.UpdateCheck }

// bindingConflict explains why name cannot be row's binding, or returns ""
// when it can.
func bindingConflict(s store.Settings, row settingRow, name string) string {
	after := s
	*row.bind(&after) = name
	var refused *store.BindingError
	if !errors.As(after.Validate(), &refused) {
		return ""
	}
	if refused.Reserved {
		return fmt.Sprintf("%s controls the drills. Choose another key.", keyName(name))
	}
	if !refused.Clash() {
		return ""
	}
	other := "dit paddle"
	if row.bind(&s) == &s.DitKey {
		other = "dah paddle"
	}
	return fmt.Sprintf("%s is the %s. Choose another key.", keyName(name), other)
}

// cycle returns the choice in all that follows v in direction dir, going round
// at the ends.
func cycle[T comparable](all []T, v T, dir int) T {
	i, n := max(slices.Index(all, v), 0), len(all)
	return all[(i+dir+n)%n]
}

// snap moves v to the next multiple of step in direction dir.
func snap(v, step, dir int) int {
	if dir > 0 {
		return (v/step + 1) * step
	}
	return (v - 1) / step * step
}

func clamp[T cmp.Ordered](v, lo, hi T) T { return min(max(v, lo), hi) }
