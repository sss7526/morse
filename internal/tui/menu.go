package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/update"
)

type menuItem struct {
	key  string
	kind drill.Kind
	// materials lists what the row offers, characters first.
	materials []materialChoice
}

// materialWidth fits the longest material label, so the descriptions line up.
const materialWidth = len("Abbreviations")

type materialChoice struct {
	material drill.Material
	about    string
}

// modeKeys gives each mode's menu row its key.
var modeKeys = map[drill.Kind]string{drill.Listen: "l", drill.Read: "r", drill.Flash: "f", drill.Send: "s"}

// about describes each menu choice by mode and material.
var about = map[drill.Course]string{
	{Kind: drill.Listen, Material: drill.Characters}:    "hear a character, press its key",
	{Kind: drill.Listen, Material: drill.Groups}:        "hear groups of five characters, type them",
	{Kind: drill.Listen, Material: drill.Prosigns}:      "hear a prosign, type its letters",
	{Kind: drill.Listen, Material: drill.Words}:         "hear a word, type it",
	{Kind: drill.Listen, Material: drill.Callsigns}:     "hear a callsign, type it",
	{Kind: drill.Listen, Material: drill.MyCalls}:       "hear your callsigns, type them",
	{Kind: drill.Listen, Material: drill.QCodes}:        "hear a Q-code, type it",
	{Kind: drill.Listen, Material: drill.Abbreviations}: "hear an abbreviation, type it",
	{Kind: drill.Read, Material: drill.Characters}:      "see a character's pattern, press its key",
	{Kind: drill.Flash, Material: drill.Characters}:     "watch a lamp key a character, press its key",
	{Kind: drill.Flash, Material: drill.Groups}:         "watch a lamp key five characters, type them",
	{Kind: drill.Send, Material: drill.Characters}:      "see a character, key it",
	{Kind: drill.Send, Material: drill.Groups}:          "see five characters, key them",
	{Kind: drill.Send, Material: drill.Prosigns}:        "see a prosign, key it as one character",
	{Kind: drill.Send, Material: drill.Words}:           "see a word, key it",
	{Kind: drill.Send, Material: drill.Callsigns}:       "see a callsign, key it",
	{Kind: drill.Send, Material: drill.MyCalls}:         "see your callsigns, key them",
	{Kind: drill.Send, Material: drill.QCodes}:          "see a Q-code, key it",
	{Kind: drill.Send, Material: drill.Abbreviations}:   "see an abbreviation, key it",
}

// menuItems holds a row per mode, offering the materials drill.Offers
// lists.
var menuItems = func() []menuItem {
	items := make([]menuItem, len(drill.Kinds))
	for i, k := range drill.Kinds {
		items[i] = menuItem{key: modeKeys[k], kind: k}
		for _, m := range drill.Offers(k) {
			items[i].materials = append(items[i].materials, materialChoice{m, about[drill.Course{Kind: k, Material: m}]})
		}
	}
	return items
}()

// title names a drill: its skill, and its material when that is not
// characters.
func title(k drill.Kind, m drill.Material) string {
	name := k.Label()
	if m != "" && m != drill.Characters {
		name += " · " + m.Label()
	}
	return name
}

type menu struct {
	cfg      *Config
	selected int
	notice   string
}

func newMenu(cfg *Config) *menu {
	return &menu{cfg: cfg}
}

func (m *menu) init() tea.Cmd { return nil }

func (m *menu) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch {
	case key.Matches(press, menuKeys.quit):
		// A held key arrives here from the screen it closed.
		if press.IsRepeat {
			return m, nil
		}
		return m, tea.Quit
	case key.Matches(press, upKey):
		m.selected = (m.selected + len(menuItems) - 1) % len(menuItems)
	case key.Matches(press, downKey):
		m.selected = (m.selected + 1) % len(menuItems)
	case key.Matches(press, menuKeys.settings):
		return newSettings(m.cfg), nil
	case key.Matches(press, menuKeys.previous, menuKeys.next):
		m.cycle(key.Matches(press, menuKeys.next))
	case key.Matches(press, menuKeys.choose):
		return m.start(menuItems[m.selected])
	case key.Matches(press, menuKeys.start):
		for i, item := range menuItems {
			if press.String() == item.key {
				m.selected = i
				return m.start(item)
			}
		}
	}
	return m, nil
}

// choice returns the index of the material the settings choose for item, or
// 0 when item does not offer it.
func (m *menu) choice(item menuItem) int {
	chosen := *m.cfg.Settings.Materials.For(item.kind)
	for i, c := range item.materials {
		if c.material == chosen {
			return i
		}
	}
	return 0
}

// cycle moves the selected row to its next or previous material and saves
// the choice.
func (m *menu) cycle(forward bool) {
	item := menuItems[m.selected]
	n := len(item.materials)
	if n < 2 {
		return
	}
	step := n - 1
	if forward {
		step = 1
	}
	next := item.materials[(m.choice(item)+step)%n].material
	m.notice, _ = m.cfg.change(func(s *store.Settings) { *s.Materials.For(item.kind) = next })
}

// characterLevel returns the level of item's character course: the level a
// new course starts at when the file has none.
func (m *menu) characterLevel(item menuItem) int {
	r := m.cfg.Progress.Find(drill.Course{Kind: item.kind, Material: drill.Characters})
	if r == nil {
		return koch.StartLevel
	}
	return r.Course.Level
}

// opens returns the level of item's character course at which mat opens, and
// whether that course has reached it. A material that is always open returns
// level 0.
func (m *menu) opens(item menuItem, mat drill.Material) (level int, open bool) {
	level = mat.Opens(koch.LCWO)
	return level, level == 0 || m.characterLevel(item) >= level
}

func (m *menu) start(item menuItem) (screen, tea.Cmd) {
	material := item.materials[m.choice(item)].material
	if level, open := m.opens(item, material); !open {
		m.notice = fmt.Sprintf("%s open when %s characters reach level %d.", material.Label(), item.kind.Label(), level)
		return m, nil
	}
	if material == drill.MyCalls && m.cfg.Settings.Calls().Empty() {
		m.notice = "Add your callsign or a contact in settings first: press O."
		return m, nil
	}
	if k := m.cfg.keyer(); m.cfg.Sound == nil && needsSound(item.kind, k) {
		m.notice = fmt.Sprintf("The %s needs audio to time its elements: %v", k.Label(), m.cfg.SoundError)
		if item.kind == drill.Listen {
			m.notice = fmt.Sprintf("Listen needs audio: %v", m.cfg.SoundError)
		}
		return m, nil
	}
	d, err := newDrill(m.cfg, item.kind, material)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	return d, nil
}

func (m *menu) view() string {
	var rows []string
	rows = append(rows, titleStyle.Render("Morse Koch trainer"), "")
	for i, item := range menuItems {
		cursor := "  "
		if i == m.selected {
			cursor = titleStyle.Render("> ")
		}
		c := item.materials[m.choice(item)]
		course := drill.Course{Kind: item.kind, Material: c.material}
		rec := m.cfg.Progress.Find(course)
		if rec == nil {
			rec = drill.NewCourseRecord(course, koch.LCWO)
		}
		left, right := " ", " "
		if i == m.selected && len(item.materials) > 1 {
			left, right = titleStyle.Render("‹"), titleStyle.Render("›")
		}
		label := c.material.Label()
		pad := strings.Repeat(" ", max(0, materialWidth-len(label)))
		desc, progress := c.about, courseLine(m.cfg, c.material, rec.Course)
		if level, open := m.opens(item, c.material); !open {
			label = dimStyle.Render(label)
			desc = fmt.Sprintf("opens at %s level %d", item.kind.Label(), level)
			progress = fmt.Sprintf("locked until characters reach level %d (now %d)", level, m.characterLevel(item))
		}
		line := fmt.Sprintf("%s%s  %-7s %s %s %s%s  %s", cursor, keyStyle.Render(strings.ToUpper(item.key)), item.kind.Label(),
			left, label, right, pad, dimStyle.Render(desc))
		rows = append(rows, line, "      "+dimStyle.Render(progress))
		if item.kind == drill.Send {
			for _, l := range keyerLines(m.cfg) {
				rows = append(rows, "      "+l)
			}
		}
	}
	rows = append(rows, "")
	s := m.cfg.Settings
	speed := fmt.Sprintf("%g WPM", s.WPM)
	if s.Speed().Farnsworth() {
		speed += fmt.Sprintf(", Farnsworth %g WPM", s.FWPM)
	}
	rows = append(rows, dimStyle.Render(fmt.Sprintf("%s   %s per session", speed, count(s.Session, "answer"))))
	// A warning names a file or an error, which can run wider than the
	// rows above and past the window's edge.
	warning := badStyle.Width(lipgloss.Width(lipgloss.JoinVertical(lipgloss.Left, rows...)))
	if m.cfg.Sound == nil {
		rows = append(rows, warning.Render(fmt.Sprintf("No audio: %v", m.cfg.SoundError)))
	}
	if m.notice != "" {
		rows = append(rows, warning.Render(m.notice))
	}
	if m.cfg.Settings.UpdateCheck && m.cfg.newerVersion != "" {
		rows = append(rows, goodStyle.Render(fmt.Sprintf("morse %s is out: %s", m.cfg.newerVersion, update.PageURL)))
	}
	rows = append(rows, "", helpLine(menuKeys.start, upKey, menuKeys.previous, menuKeys.settings, menuKeys.quit))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// keyerLines describes the send drill's keyer and its keys, and why the
// keyers that need key releases are unavailable when they are.
func keyerLines(cfg *Config) []string {
	s := cfg.Settings
	kind := cfg.keyer()
	lines := []string{dimStyle.Render("keyer: ") + kind.Label() + dimStyle.Render(" on "+keyNames(s, kind))}
	if !cfg.releases {
		lines = append(lines, dimStyle.Render("Straight key and iambic need key release events,"),
			dimStyle.Render("and this terminal has sent none."))
	}
	return lines
}

// keyNames names the keys that keyer k sends with.
func keyNames(s store.Settings, k keyer.Kind) string {
	if k == keyer.Straight {
		return keyName(s.StraightKey)
	}
	return fmt.Sprintf("%s dit   %s dah", keyName(s.DitKey), keyName(s.DahKey))
}

// keyName returns a binding as the screen shows it.
func keyName(name string) string {
	if name == "space" {
		return "Space"
	}
	return name
}

// progressWidth is the most columns the newest characters take on a
// progress line, ten single characters with spaces between, so that a
// complete course's line fits an 80-column terminal under a menu row.
const progressWidth = 19

// courseLine summarizes the course of material m: the learner's callsigns
// for My calls, and progressLine for the others.
func courseLine(cfg *Config, m drill.Material, c koch.Progress) string {
	if m == drill.MyCalls {
		return callsLine(cfg.Settings.Calls(), c)
	}
	return progressLine(c)
}

// progressLine summarizes a course: level, the newest characters, and
// accuracy over the promotion window.
func progressLine(c koch.Progress) string {
	unlocked := c.Characters()
	var newest []string
	width := -1
	for _, r := range slices.Backward(unlocked) {
		label := code.Label(string(r))
		if width+1+len(label) > progressWidth {
			break
		}
		width += 1 + len(label)
		newest = append(newest, label)
	}
	slices.Reverse(newest)
	chars := strings.Join(newest, " ")
	if len(newest) < len(unlocked) {
		chars = "… " + chars
	}
	right, total := c.Accuracy()
	window := windowText(right, total)
	switch {
	case c.Complete() && total == 0:
		window = "course complete"
	case c.Complete():
		window += ", course complete"
	case total == 0:
		window = "no answers at this level"
	}
	return fmt.Sprintf("level %d of %d  %s  (%s)", c.Level, len([]rune(c.Order)), chars, window)
}

// windowText gives the accuracy over a course's recent answers.
func windowText(right, total int) string {
	return fmt.Sprintf("last %d: %s", total, drill.Percent(right, total))
}

func unlockedLine(chars []rune) string {
	return goodStyle.Render("Unlocked " + labels(chars))
}

// labels shows chars with spaces between.
func labels(chars []rune) string {
	out := make([]string, len(chars))
	for i, r := range chars {
		out[i] = code.Label(string(r))
	}
	return strings.Join(out, " ")
}
