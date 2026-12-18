package tui

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// toneSample is what the settings screen plays after a tone or volume
// change.
var toneSample = []timing.Span{{Down: true, Duration: 300 * time.Millisecond}}

// settingRow is one line of the settings screen. A row with adjust changes
// by steps on left and right, a row with bind takes the next key pressed, a
// row with open opens another screen on Enter, and a row without value
// resets progress after a confirmation.
type settingRow struct {
	label  string
	value  func(*Config) string
	adjust func(s *store.Settings, dir int)
	bind   func(s *store.Settings) *string
	open   func(*Config) screen
	reset  drill.Kind // the mode whose courses a reset row clears; "" clears every mode
	gap    bool       // a blank line comes before the row
	hint   string     // the line under the list while the row is selected, in place of its kind's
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

// scopeLabel names one of a reset row's scopes.
func scopeLabel(m drill.Material) string {
	if m == "" {
		return "All"
	}
	return m.Label()
}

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
	{label: "Callsigns", value: callsValue, open: func(c *Config) screen { return newCalls(c) }},
	{label: "Check for updates", value: updateCheckValue, adjust: toggleUpdateCheck,
		hint: "Left and right turn it on or off. morse asks GitHub when it starts."},
	{label: "Reset listen progress", reset: drill.Listen, gap: true},
	{label: "Reset read progress", reset: drill.Read},
	{label: "Reset flash progress", reset: drill.Flash},
	{label: "Reset send progress", reset: drill.Send},
	{label: "Reset all progress"},
}

func farnsworthValue(c *Config) string {
	s := c.Settings
	if !s.Speed().Farnsworth() {
		return "off"
	}
	return fmt.Sprintf("%g WPM", s.FWPM)
}

func keyerValue(c *Config) string {
	k := c.Settings.Keyer
	if k != c.keyer() {
		return k.Label() + dimStyle.Render("  (tap paddle here: no key releases)")
	}
	return k.Label()
}

// The settings screen's steps, within the bounds store gives.
const (
	sessionStep = 5
	pauseStep   = 100 // milliseconds
	toneStep    = 10
	volumeSteps = 20 // 5% each
)

func stepWPM(s *store.Settings, dir int) {
	s.WPM = clamp(math.Round(s.WPM)+float64(dir), store.MinWPM, store.MaxWPM)
	if !s.Speed().Farnsworth() {
		s.FWPM = 0
	}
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
	s.Session = int(clamp(float64(snap(s.Session, sessionStep, dir)), store.MinSession, store.MaxSession))
}

func stepPause(s *store.Settings, dir int) {
	s.PauseMS = int(clamp(float64(snap(s.PauseMS, pauseStep, dir)), 0, float64(store.MaxPause.Milliseconds())))
}

func toggleUpdateCheck(s *store.Settings, _ int) { s.UpdateCheck = !s.UpdateCheck }

func updateCheckValue(c *Config) string {
	if c.Settings.UpdateCheck {
		return "on"
	}
	return "off"
}

func stepKeyer(s *store.Settings, dir int) {
	i := 0
	for j, k := range keyer.Kinds {
		if k == s.Keyer {
			i = j
		}
	}
	n := len(keyer.Kinds)
	s.Keyer = keyer.Kinds[(i+dir+n)%n]
}

// snap moves v to the next multiple of step in direction dir.
func snap(v, step, dir int) int {
	if dir > 0 {
		return (v/step + 1) * step
	}
	return (v - 1) / step * step
}

func clamp(v, lo, hi float64) float64 {
	return math.Min(math.Max(v, lo), hi)
}

type settingsScreen struct {
	cfg      *Config
	selected int
	binding  bool // the next key press sets the selected row's binding
	confirm  bool // the next key press confirms or cancels the selected reset
	scope    int  // the selected reset row's scope, an index into its scopes
	notice   string
}

func newSettings(cfg *Config) *settingsScreen {
	return &settingsScreen{cfg: cfg}
}

func (s *settingsScreen) init() tea.Cmd { return nil }

func (s *settingsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	row := settingRows[s.selected]
	switch {
	case s.binding:
		if press.IsRepeat {
			return s, nil
		}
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
		// A held key would carry on through the menu, which quits on it.
		if press.IsRepeat {
			return s, nil
		}
		return newMenu(s.cfg), nil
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
			return row.open(s.cfg), nil
		case row.isReset():
			s.confirm = true
		}
	}
	return s, nil
}

// change applies edit to the settings in effect, carries the settings it
// changed into the saved ones, and saves them. It reports whether the change
// took effect, with a notice for the screen: why it did not, or what failed
// after it did, such as the save. A tone or volume change plays a sample of
// the new tone.
func (c *Config) change(edit func(*store.Settings)) (notice string, applied bool) {
	before := c.Settings
	after := before
	edit(&after)
	saved := c.Saved
	carry(&saved, before, after)
	if err := after.Validate(); err != nil {
		return err.Error(), false
	}
	if err := saved.Validate(); err != nil {
		return "the saved settings would be invalid: " + err.Error(), false
	}
	c.Settings, c.Saved = after, saved
	if c.SaveSettings != nil {
		if err := c.SaveSettings(saved); err != nil {
			notice = "settings not saved: " + err.Error()
		}
	}
	if after.Tone != before.Tone || after.Volume != before.Volume {
		if err := c.sound().SetTone(after.Tone, after.Volume); err != nil {
			return err.Error(), true
		}
		c.sound().Stop()
		c.sound().Play(toneSample, 0)
	}
	return notice, true
}

// saveProgress saves the progress file and returns the notice that reports
// a failure, or "" when the save succeeds or nothing saves.
func (c *Config) saveProgress() string {
	if c.Save == nil {
		return ""
	}
	if err := c.Save(c.Progress); err != nil {
		return "progress not saved: " + err.Error()
	}
	return ""
}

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

// carry copies into saved each setting that differs between before and
// after.
func carry(saved *store.Settings, before, after store.Settings) {
	if after.WPM != before.WPM {
		saved.WPM = after.WPM
	}
	if after.FWPM != before.FWPM {
		saved.FWPM = after.FWPM
	}
	if after.Tone != before.Tone {
		saved.Tone = after.Tone
	}
	if after.Volume != before.Volume {
		saved.Volume = after.Volume
	}
	if after.Session != before.Session {
		saved.Session = after.Session
	}
	if after.PauseMS != before.PauseMS {
		saved.PauseMS = after.PauseMS
	}
	if after.Keyer != before.Keyer {
		saved.Keyer = after.Keyer
	}
	if after.StraightKey != before.StraightKey {
		saved.StraightKey = after.StraightKey
	}
	if after.DitKey != before.DitKey {
		saved.DitKey = after.DitKey
	}
	if after.DahKey != before.DahKey {
		saved.DahKey = after.DahKey
	}
	if after.Callsign != before.Callsign {
		saved.Callsign = after.Callsign
	}
	if !slices.Equal(after.Contacts, before.Contacts) {
		saved.Contacts = slices.Clone(after.Contacts)
	}
	if after.UpdateCheck != before.UpdateCheck {
		saved.UpdateCheck = after.UpdateCheck
	}
	for _, k := range drill.Kinds {
		if m := *after.Materials.For(k); m != *before.Materials.For(k) {
			*saved.Materials.For(k) = m
		}
	}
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

// resetWhat names what the selected reset row clears in its current scope,
// as in "listen groups progress".
func (s *settingsScreen) resetWhat(row settingRow) string {
	if c, ok := s.resetCourse(row); ok {
		return c.Name() + " progress"
	}
	return "all progress"
}

func (s *settingsScreen) resetProgress(row settingRow) {
	what := s.resetWhat(row)
	if c, ok := s.resetCourse(row); ok {
		s.cfg.Progress.Clear(c)
	} else {
		s.cfg.Progress.ClearAll()
	}
	s.notice = strings.ToUpper(what[:1]) + what[1:] + " reset."
	if notice := s.cfg.saveProgress(); notice != "" {
		s.notice = notice
	}
}

func (s *settingsScreen) view() string {
	rows := []string{titleStyle.Render("Settings"), ""}
	width := 0
	for _, r := range settingRows {
		if !r.isReset() {
			width = max(width, len(r.label))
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
			line = fmt.Sprintf("%s%-*s  %s", cursor, width, r.label, r.value(s.cfg))
		}
		rows = append(rows, line)
	}
	rows = append(rows, "", s.status())
	rows = append(rows, "", helpLine(upKey, settingsKeys.previous, settingsKeys.choose, settingsKeys.back))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// status is the line under the list: a prompt while a key press is
// awaited, the last notice, or a hint for the selected row.
func (s *settingsScreen) status() string {
	row := settingRows[s.selected]
	switch {
	case s.binding:
		return keyStyle.Render(fmt.Sprintf("Press the new key for %s. Esc cancels.", strings.ToLower(row.label)))
	case s.confirm:
		return badStyle.Render("Reset " + s.resetWhat(row) + "? Y resets, any other key cancels.")
	case s.notice != "":
		return keyStyle.Render(s.notice)
	case row.hint != "":
		return dimStyle.Render(row.hint)
	case row.adjust != nil:
		return dimStyle.Render("Left and right change it; changes save at once.")
	case row.bind != nil:
		return dimStyle.Render("Enter, then press the key to use.")
	case row.open != nil:
		return dimStyle.Render("Enter edits your callsign and your contacts'.")
	case row.scopes() != nil:
		return dimStyle.Render("Left and right choose every course or one material. Enter, then Y to confirm.")
	}
	return dimStyle.Render("Enter, then Y to confirm.")
}
