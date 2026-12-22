package tui

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

var settingRows = []settingRow{
	{label: "Character speed", value: func(c *Config) string { return fmt.Sprintf("%g WPM", c.Settings.WPM) }, adjust: stepWPM},
	{label: "Farnsworth speed", value: farnsworthValue, adjust: stepFWPM},
	{label: "Tone", value: func(c *Config) string { return fmt.Sprintf("%g Hz", c.Settings.Tone) }, adjust: stepTone},
	{label: "Volume", value: func(c *Config) string { return fmt.Sprintf("%.0f%%", c.Settings.Volume*100) }, adjust: stepVolume},
	{label: "Answers per session", value: func(c *Config) string { return fmt.Sprint(c.Settings.Session) }, adjust: stepSession},
	{label: "Pause after correct", value: func(c *Config) string { return fmt.Sprintf("%.1f s", c.Settings.Pause().Seconds()) }, adjust: stepPause},
	{label: "Keyer", value: keyerValue, adjust: stepKeyer},
	keyRow("Straight key", func(s *store.Settings) *string { return &s.StraightKey }),
	keyRow("Dit paddle", func(s *store.Settings) *string { return &s.DitKey }),
	keyRow("Dah paddle", func(s *store.Settings) *string { return &s.DahKey }),
	{label: "Callsigns", value: callsValue, open: func(s *settingsScreen) screen { return newCalls(s) }},
	{label: "Check for updates", value: updateCheckValue, adjust: toggleUpdateCheck,
		note: "Asks GitHub when morse starts."},
	{label: "Reset listen progress", reset: drill.Listen, gap: true},
	{label: "Reset read progress", reset: drill.Read},
	{label: "Reset flash progress", reset: drill.Flash},
	{label: "Reset send progress", reset: drill.Send},
	{label: "Reset all progress"},
}

// The settings screen's steps, within the bounds store gives.
const (
	sessionStep = 5
	pauseStep   = 100 // milliseconds
	toneStep    = 10
	volumeSteps = 20 // 5% each
)

const (
	// settingsWidth holds the widest row, question and key help, so the
	// centered screen stays in place as the lines under the list change.
	settingsWidth = 72
	// statusLines is the room kept for the status, enough for a wrapped
	// notice while the screen still fits 24 lines.
	statusLines = 2
)

type settingsScreen struct {
	cfg      *Config
	menu     *menu // the menu to return to
	selected int
	binding  bool // the next key press sets the selected row's binding
	confirm  bool // the next key press confirms or cancels the selected reset
	scope    int  // the selected reset row's scope, an index into its scopes
	notice   string
}

func newSettings(m *menu) *settingsScreen {
	return &settingsScreen{cfg: m.cfg, menu: m}
}

func (s *settingsScreen) init() tea.Cmd { return nil }

func (s *settingsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok || repeats(press, upKey, downKey, settingsKeys.previous, settingsKeys.next) {
		return s, nil
	}
	row := settingRows[s.selected]
	switch {
	case (s.binding || s.confirm) && press.IsRepeat:
		return s, nil
	case s.binding:
		s.binding = false
		if key.Matches(press, settingsKeys.cancel) {
			s.notice = ""
			return s, nil
		}
		name := press.String()
		if msg := bindingConflict(s.cfg.Settings, row, name); msg != "" {
			s.notice = msg
			return s, nil
		}
		s.notice, _ = s.cfg.change(func(st *store.Settings) { *row.bind(st) = name })
		return s, nil
	case s.confirm:
		s.confirm = false
		if !key.Matches(press, settingsKeys.confirm) {
			s.notice = "Reset canceled."
			return s, nil
		}
		s.resetProgress(row)
		return s, nil
	}

	s.notice = ""
	switch {
	case key.Matches(press, settingsKeys.back):
		return s.menu, nil
	case key.Matches(press, upKey):
		s.selected = (s.selected + len(settingRows) - 1) % len(settingRows)
		s.scope = 0
	case key.Matches(press, downKey):
		s.selected = (s.selected + 1) % len(settingRows)
		s.scope = 0
	case key.Matches(press, settingsKeys.previous, settingsKeys.next):
		dir := 1
		if key.Matches(press, settingsKeys.previous) {
			dir = -1
		}
		if row.adjust != nil {
			s.notice, _ = s.cfg.change(func(st *store.Settings) { row.adjust(st, dir) })
			return s, nil
		}
		if n := len(row.scopes()); n > 0 {
			s.scope = (s.scope + n + dir) % n
		}
	case key.Matches(press, settingsKeys.choose):
		switch {
		case row.bind != nil:
			s.binding = true
		case row.open != nil:
			return row.open(s), nil
		case row.isReset():
			s.confirm = true
		}
	}
	return s, nil
}

func (s *settingsScreen) resetProgress(row settingRow) {
	forget, forgetSaved := s.cfg.Progress.ClearAll, Store.ClearAll
	if c, ok := s.resetCourse(row); ok {
		forget = func() { s.cfg.Progress.Clear(c) }
		forgetSaved = func(st Store) error { return st.Clear(c) }
	}
	// The next answer saves its course over the rows the store holds, so a
	// failed reset has to leave the progress in memory too.
	if s.notice = s.cfg.keep("progress not reset", forgetSaved); s.notice != "" {
		return
	}
	forget()
	what := s.resetWhat(row)
	s.notice = strings.ToUpper(what[:1]) + what[1:] + " reset."
}

// resetWhat names what the selected reset row clears in its current scope,
// as in "listen groups progress".
func (s *settingsScreen) resetWhat(row settingRow) string {
	if c, ok := s.resetCourse(row); ok {
		return c.Name() + " progress"
	}
	return "all progress"
}

// resetCourse returns the course the reset row clears in its current
// scope, where a course without a material stands for the whole mode, and
// false on the row that clears all progress.
func (s *settingsScreen) resetCourse(row settingRow) (drill.Course, bool) {
	if row.reset == "" {
		return drill.Course{}, false
	}
	c := drill.Course{Kind: row.reset}
	if scopes := row.scopes(); scopes != nil {
		c.Material = scopes[s.scope]
	}
	return c, true
}

func (s *settingsScreen) view() string {
	rows := []string{titleStyle.Render("Settings"), ""}
	width := 0
	for _, r := range settingRows {
		if !r.isReset() {
			width = max(width, lipgloss.Width(r.label))
		}
	}
	for i, r := range settingRows {
		if r.gap {
			rows = append(rows, "")
		}
		cursor := "  "
		if i == s.selected {
			cursor = titleStyle.Render("> ")
		}
		line := cursor + r.label
		if scopes := r.scopes(); scopes != nil && i == s.selected {
			line += "  " + titleStyle.Render("‹") + " " + scopeLabel(scopes[s.scope]) + " " + titleStyle.Render("›")
		}
		if !r.isReset() {
			line = cursor + lipgloss.PlaceHorizontal(width, lipgloss.Left, r.label) + "  " + r.value(s.cfg)
		}
		rows = append(rows, line)
	}
	rows = append(rows, "", lipgloss.NewStyle().Width(settingsWidth).Height(statusLines).Render(s.status()))
	rows = append(rows, helpLine(s.help()...))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// status is the text under the list: a question while a key press is
// awaited, the last notice, or the selected row's note.
func (s *settingsScreen) status() string {
	row := settingRows[s.selected]
	switch {
	case s.binding:
		return keyStyle.Render(fmt.Sprintf("Press the new key for %s. Esc cancels.", strings.ToLower(row.label)))
	case s.confirm:
		return badStyle.Render("Reset " + s.resetWhat(row) + "? Y resets, any other key cancels.")
	case s.notice != "":
		return keyStyle.Render(s.notice)
	}
	return dimStyle.Render(row.note)
}

// help returns the bindings the selected row takes, each named for what it
// does there. It returns none while a question waits, which names its own
// keys.
func (s *settingsScreen) help() []key.Binding {
	if s.binding || s.confirm {
		return nil
	}
	row := settingRows[s.selected]
	change, choose := settingsKeys.previous, settingsKeys.choose
	change.SetEnabled(row.adjust != nil || row.scopes() != nil)
	choose.SetEnabled(row.adjust == nil)
	switch {
	case row.bind != nil:
		choose.SetHelp("Enter", "rebind")
	case row.open != nil:
		choose.SetHelp("Enter", "edit")
	case row.scopes() != nil:
		change.SetHelp("left/right", "material")
	}
	return []key.Binding{upKey, change, choose, settingsKeys.back}
}

// settingRow is one line of the settings screen. A row with adjust changes
// by steps on left and right, a row with bind takes the next key pressed, a
// row with open opens another screen on Enter, and a row without value
// resets progress after a confirmation.
type settingRow struct {
	label  string
	value  func(*Config) string
	adjust func(s *store.Settings, dir int)
	bind   func(s *store.Settings) *string
	open   func(*settingsScreen) screen
	reset  drill.Kind // the mode whose courses a reset row clears; "" clears every mode
	gap    bool       // a blank line comes before the row
	note   string     // the text under the list while the row is selected
}

// keyRow is the row of the key binding that bind points to.
func keyRow(label string, bind func(*store.Settings) *string) settingRow {
	return settingRow{label: label, value: func(c *Config) string { return keyName(*bind(&c.Settings)) }, bind: bind}
}

func (r settingRow) isReset() bool {
	return r.value == nil
}

// scopes returns what left and right choose among on a reset row whose
// skill offers more than one material: "" for every course of the skill,
// then each material. It returns nil for any other row.
func (r settingRow) scopes() []drill.Material {
	if !r.isReset() || r.reset == "" {
		return nil
	}
	materials := drill.Offers(r.reset)
	if len(materials) < 2 {
		return nil
	}
	return append([]drill.Material{""}, materials...)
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

func stepTone(s *store.Settings, dir int) {
	s.Tone = clamp(math.Round(s.Tone/toneStep+float64(dir))*toneStep, store.MinTone, store.MaxTone)
}

func stepVolume(s *store.Settings, dir int) {
	s.Volume = clamp(math.Round(s.Volume*volumeSteps+float64(dir))/volumeSteps, 0, store.MaxVolume)
}

func stepSession(s *store.Settings, dir int) {
	s.Session = clamp(snap(s.Session, sessionStep, dir), store.MinSession, store.MaxSession)
}

func stepPause(s *store.Settings, dir int) {
	s.PauseMS = clamp(snap(s.PauseMS, pauseStep, dir), 0, int(store.MaxPause.Milliseconds()))
}

func keyerValue(c *Config) string {
	k := c.Settings.Keyer
	if k != c.keyer() {
		return k.Label() + dimStyle.Render("  (tap paddle here: no key releases)")
	}
	return k.Label()
}

func stepKeyer(s *store.Settings, dir int) {
	i := max(slices.Index(keyer.Kinds, s.Keyer), 0)
	n := len(keyer.Kinds)
	s.Keyer = keyer.Kinds[(i+dir+n)%n]
}

// callsValue summarizes the callsigns on the settings screen.
func callsValue(c *Config) string { return callsSummary(c.Settings.Calls()) }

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

// scopeLabel names one of a reset row's scopes.
func scopeLabel(m drill.Material) string {
	if m == "" {
		return "All"
	}
	return m.Label()
}

// snap moves v to the next multiple of step in direction dir.
func snap(v, step, dir int) int {
	if dir > 0 {
		return (v/step + 1) * step
	}
	return (v - 1) / step * step
}

func clamp[T cmp.Ordered](v, lo, hi T) T { return min(max(v, lo), hi) }
