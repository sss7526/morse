package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

const menuTitle = "Morse Koch trainer"

// materialWidth fits the longest label of a row's choices, so the descriptions line up.
var materialWidth = func() int {
	w := lipgloss.Width(freeLabel)
	for _, item := range menuItems {
		for _, c := range item.materials {
			w = max(w, lipgloss.Width(c.material.Label()))
		}
	}
	return w
}()

// skillKeys gives each skill's menu row its key.
var skillKeys = map[drill.Skill]string{drill.Listen: "l", drill.Read: "r", drill.Flash: "f", drill.Send: "s"}

// about describes each menu choice by skill and material.
var about = map[drill.Course]string{
	{Skill: drill.Listen, Material: drill.Characters}:    "hear a character, press its key",
	{Skill: drill.Listen, Material: drill.Groups}:        "hear groups of five characters, type them",
	{Skill: drill.Listen, Material: drill.Prosigns}:      "hear a prosign, type its letters",
	{Skill: drill.Listen, Material: drill.Words}:         "hear a word, type it",
	{Skill: drill.Listen, Material: drill.Callsigns}:     "hear a callsign, type it",
	{Skill: drill.Listen, Material: drill.MyCalls}:       "hear your callsigns, type them",
	{Skill: drill.Listen, Material: drill.QCodes}:        "hear a Q-code, type it",
	{Skill: drill.Listen, Material: drill.Abbreviations}: "hear an abbreviation, type it",
	{Skill: drill.Listen, Material: drill.Phrases}:       "hear a QSO phrase, type it",
	{Skill: drill.Read, Material: drill.Characters}:      "see a character's pattern, press its key",
	{Skill: drill.Flash, Material: drill.Characters}:     "watch a lamp, press its key",
	{Skill: drill.Flash, Material: drill.Groups}:         "watch a lamp, type five characters",
	{Skill: drill.Flash, Material: drill.Prosigns}:       "watch a lamp, type its letters",
	{Skill: drill.Flash, Material: drill.Words}:          "watch a lamp, type the word",
	{Skill: drill.Flash, Material: drill.Callsigns}:      "watch a lamp, type the callsign",
	{Skill: drill.Send, Material: drill.Characters}:      "see a character, key it",
	{Skill: drill.Send, Material: drill.Groups}:          "see five characters, key them",
	{Skill: drill.Send, Material: drill.Prosigns}:        "see a prosign, key it as one character",
	{Skill: drill.Send, Material: drill.Words}:           "see a word, key it",
	{Skill: drill.Send, Material: drill.Callsigns}:       "see a callsign, key it",
	{Skill: drill.Send, Material: drill.MyCalls}:         "see your callsigns, key them",
	{Skill: drill.Send, Material: drill.QCodes}:          "see a Q-code, key it",
	{Skill: drill.Send, Material: drill.Abbreviations}:   "see an abbreviation, key it",
	{Skill: drill.Send, Material: drill.Phrases}:         "see a QSO phrase, key it",
}

// menuItems holds a row per skill, offering the materials drill.Offers
// lists.
var menuItems = func() []menuItem {
	items := make([]menuItem, len(drill.Skills))
	for i, skill := range drill.Skills {
		items[i] = menuItem{key: skillKeys[skill], skill: skill}
		for _, m := range drill.Offers(skill) {
			items[i].materials = append(items[i].materials, materialChoice{m, about[drill.Course{Skill: skill, Material: m}]})
		}
	}
	return items
}()

// spokenItems holds the rows a screen reader can use: the skills that need no
// eyes, with the materials that have spoken lines.
var spokenItems = []menuItem{spokenItem(drill.Listen), spokenItem(drill.Send)}

type menuItem struct {
	key   string
	skill drill.Skill
	// materials lists what the row offers, characters first.
	materials []materialChoice
}

type materialChoice struct {
	material drill.Material
	about    string
}

func spokenItem(skill drill.Skill) menuItem {
	item := menuItem{key: skillKeys[skill], skill: skill}
	for _, m := range []drill.Material{drill.Characters, drill.Prosigns} {
		item.materials = append(item.materials, materialChoice{m, about[drill.Course{Skill: skill, Material: m}]})
	}
	return item
}

type menu struct {
	cfg      *Config
	selected int
	notice   string
}

// newMenu opens the menu with skill's row selected.
func newMenu(cfg *Config, skill drill.Skill) *menu {
	m := &menu{cfg: cfg}
	m.selected = slices.IndexFunc(m.items(), func(item menuItem) bool { return item.skill == skill })
	return m
}

// init asks the terminal for its background color, which picks the palette.
// Bubble Tea sends no later change, so each return to the menu asks again.
func (m *menu) init() tea.Cmd {
	if !m.cfg.speaks() {
		return tea.RequestBackgroundColor
	}
	m.cfg.say("Menu", m.spokenRow(), m.notice)
	if m.cfg.Sound == nil {
		m.cfg.say(m.noAudio())
	}
	m.cfg.say(m.release())
	return nil
}

func (m *menu) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok || repeats(press, upKey, downKey, menuKeys.previous, menuKeys.next) {
		return m, nil
	}
	items := m.items()
	switch {
	case key.Matches(press, menuKeys.quit):
		return m, tea.Quit
	case key.Matches(press, upKey):
		m.selected = (m.selected + len(items) - 1) % len(items)
		m.cfg.say(m.spokenRow())
	case key.Matches(press, downKey):
		m.selected = (m.selected + 1) % len(items)
		m.cfg.say(m.spokenRow())
	case key.Matches(press, menuKeys.settings):
		m.notice = ""
		return newSettings(m), nil
	case key.Matches(press, menuKeys.progress) && m.cfg.speaks():
		m.cfg.say("The progress pages have no spoken form")
	case key.Matches(press, menuKeys.progress):
		return newOverview(m.cfg, items[m.selected].skill), nil
	case key.Matches(press, menuKeys.previous, menuKeys.next):
		m.cycle(key.Matches(press, menuKeys.next))
		m.cfg.say(m.spokenChoice(items[m.selected]), m.notice)
	case key.Matches(press, menuKeys.choose):
		return m.start(items[m.selected])
	case key.Matches(press, menuKeys.start):
		for i, item := range items {
			if strings.EqualFold(press.String(), item.key) {
				m.selected = i
				return m.start(item)
			}
		}
	}
	return m, nil
}

// items returns the rows of the menu.
func (m *menu) items() []menuItem {
	if m.cfg.speaks() {
		return spokenItems
	}
	return menuItems
}

// spokenRow says the selected row.
func (m *menu) spokenRow() string {
	item := m.items()[m.selected]
	return item.skill.Label() + ", " + m.spokenChoice(item)
}

// spokenChoice says item's material and where its course stands.
func (m *menu) spokenChoice(item menuItem) string {
	course := drill.Course{Skill: item.skill, Material: item.materials[m.choice(item)].material}
	return strings.ToLower(course.Material.Label()) + ", " + spokenLevel(m.cfg, course, m.cfg.Progress.Standing(course))
}

// cycle moves the selected row to its next or previous choice and saves it. On
// the Send row free keying follows the materials.
func (m *menu) cycle(forward bool) {
	item := m.items()[m.selected]
	n, at := len(item.materials), m.choice(item)
	free := n
	if item.skill == drill.Send && !m.cfg.speaks() {
		n++
	}
	if m.free(item) {
		at = free
	}
	if n < 2 {
		return
	}
	step := n - 1
	if forward {
		step = 1
	}
	next := (at + step) % n
	m.notice, _ = m.cfg.change(func(s *store.Settings) {
		if item.skill == drill.Send {
			s.FreeKeying = next == free
		}
		if next != free {
			*s.Materials.For(item.skill) = item.materials[next].material
		}
	})
}

// free reports whether item's row shows free keying in place of a material.
func (m *menu) free(item menuItem) bool {
	return item.skill == drill.Send && m.cfg.Settings.FreeKeying && !m.cfg.speaks()
}

// choice returns the index of the material the settings choose for item, or
// 0 when item does not offer it.
func (m *menu) choice(item menuItem) int {
	chosen := *m.cfg.Settings.Materials.For(item.skill)
	for i, c := range item.materials {
		if c.material == chosen {
			return i
		}
	}
	return 0
}

// start opens item's drill, or says why it cannot.
func (m *menu) start(item menuItem) (screen, tea.Cmd) {
	next, cmd := m.open(item)
	if next == screen(m) {
		m.cfg.say(m.notice)
	}
	return next, cmd
}

func (m *menu) open(item menuItem) (screen, tea.Cmd) {
	if m.free(item) {
		return m.startFree()
	}
	material := item.materials[m.choice(item)].material
	course := drill.Course{Skill: item.skill, Material: material}
	if o := m.cfg.Progress.Opens(course); !o.Open() {
		m.notice = fmt.Sprintf("%s open when %s characters reach level %d.", material.Label(), item.skill.Label(), o.Level)
		return m, nil
	}
	if material == drill.MyCalls && m.cfg.Settings.Calls().Empty() {
		m.notice = "Add your callsign or a contact in settings first: press O."
		return m, nil
	}
	if notice := m.soundNotice(item.skill); notice != "" {
		m.notice = notice
		return m, nil
	}
	d, err := newDrill(m.cfg, course)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	return d, nil
}

func (m *menu) startFree() (screen, tea.Cmd) {
	if m.notice = m.soundNotice(drill.Send); m.notice != "" {
		return m, nil
	}
	f, err := newFree(m.cfg)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	return f, nil
}

// soundNotice says why skill cannot start without sound, or returns "" when it
// can start.
func (m *menu) soundNotice(skill drill.Skill) string {
	k := m.cfg.keyer()
	switch {
	case m.cfg.Sound != nil || !needsSound(skill, k):
		return ""
	case skill == drill.Listen:
		return fmt.Sprintf("Listen needs audio: %v", m.cfg.SoundError)
	}
	return fmt.Sprintf("The %s needs audio to time its elements: %v", k.Label(), m.cfg.SoundError)
}

func (m *menu) view() (string, *tea.Cursor) {
	if m.cfg.compact() {
		return m.compactView()
	}
	var rows []string
	rows = append(rows, titleStyle.Render(menuTitle), "")
	at := 0
	for i, item := range menuItems {
		cursor := "  "
		if i == m.selected {
			cursor, at = titleStyle.Render("> "), len(rows)
		}
		left, right := " ", " "
		if i == m.selected && len(item.materials) > 1 {
			left, right = titleStyle.Render("‹"), titleStyle.Render("›")
		}
		label, desc, progress := m.describe(item)
		pad := strings.Repeat(" ", max(0, materialWidth-lipgloss.Width(label)))
		line := fmt.Sprintf("%s%s  %s %s %s %s%s  %s", cursor, keyStyle.Render(strings.ToUpper(item.key)),
			lipgloss.PlaceHorizontal(7, lipgloss.Left, item.skill.Label()), left, label, right, pad, dimStyle.Render(desc))
		rows = append(rows, line, "      "+dimStyle.Render(progress))
		if item.skill == drill.Send {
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
	noise := ""
	if s.Noise > 0 {
		noise = "noise " + noiseText(s.Noise) + "   "
	}
	rows = append(rows, dimStyle.Render(fmt.Sprintf("%s   %s%s per session", speed, noise, count(s.Session, "answer"))))
	// A warning names a file or an error, and the release notice a version
	// and a web page, any of which can run wider than the rows above and past
	// the window's edge.
	width := lipgloss.Width(lipgloss.JoinVertical(lipgloss.Left, rows...))
	warning := badStyle.Width(width)
	if m.cfg.Sound == nil {
		rows = append(rows, warning.Render(m.noAudio()))
	}
	if m.notice != "" {
		rows = append(rows, warning.Render(m.notice))
	}
	if release := m.release(); release != "" {
		rows = append(rows, goodStyle.Width(width).Render(release))
	}
	rows = append(rows, "", helpLine(m.cfg.columns(), m.help()...))
	return lipgloss.JoinVertical(lipgloss.Left, rows...), cursorAt(at)
}

// compactView draws the menu in the compact layout: a line for each skill, then
// the notices, with what the selected row does above them where both fit.
func (m *menu) compactView() (string, *tea.Cursor) {
	width := m.cfg.columns()
	rows := []string{titleStyle.Render(menuTitle)}
	about := ""
	for i, item := range menuItems {
		cursor, left, right := "  ", " ", " "
		label, desc, _ := m.describe(item)
		if i == m.selected {
			cursor, about = titleStyle.Render("> "), dimStyle.Render(desc)
			if len(item.materials) > 1 {
				left, right = titleStyle.Render("‹"), titleStyle.Render("›")
			}
		}
		pad := strings.Repeat(" ", max(0, materialWidth-lipgloss.Width(label)))
		rows = append(rows, fmt.Sprintf("%s%s %-6s %s%s%s%s  %s", cursor, keyStyle.Render(strings.ToUpper(item.key)),
			item.skill.Label(), left, label, right, pad, m.level(item)))
	}
	var notices []string
	if m.notice != "" {
		notices = append(notices, badStyle.Render(m.notice))
	}
	if m.cfg.Sound == nil {
		notices = append(notices, badStyle.Render(m.noAudio()))
	}
	if release := m.release(); release != "" {
		notices = append(notices, goodStyle.Render(release))
	}
	help := helpLine(width, m.help()...)
	// Blank lines set the text apart from the rows above and the help below.
	left := m.cfg.height - len(rows) - lipgloss.Height(help) - 2
	text := lipgloss.Wrap(strings.Join(append([]string{about}, notices...), "\n"), width, "")
	if len(notices) > 0 && lipgloss.Height(text) > left {
		text = strings.Join(notices, "\n")
	}
	rows = append(rows, "", lipgloss.NewStyle().Width(width).Height(2).Render(clip(text, width, left)), "", help)
	return lipgloss.JoinVertical(lipgloss.Left, rows...), cursorAt(1 + m.selected)
}

// level returns the level of item's course against the levels there are, or
// "locked". Free keying and the learner's callsigns have none.
func (m *menu) level(item menuItem) string {
	course := drill.Course{Skill: item.skill, Material: item.materials[m.choice(item)].material}
	switch {
	case m.free(item) || course.Material == drill.MyCalls:
		return ""
	case !m.cfg.Progress.Opens(course).Open():
		return dimStyle.Render("locked")
	}
	return dimStyle.Render(shortLevel(m.cfg.Progress.Standing(course)))
}

func (m *menu) noAudio() string { return fmt.Sprintf("No audio: %v", m.cfg.SoundError) }

// release names a newer release, or is "" when there is none to name.
func (m *menu) release() string {
	if !m.cfg.Settings.UpdateCheck || m.cfg.newerVersion == "" {
		return ""
	}
	return fmt.Sprintf("morse %s is available: %s", m.cfg.newerVersion, m.cfg.ReleasePage)
}

func (m *menu) help() []key.Binding {
	if m.cfg.speaks() {
		return []key.Binding{startKey(m.items()), menuKeys.arrows, menuKeys.settings, menuKeys.quit}
	}
	return []key.Binding{menuKeys.start, menuKeys.arrows, menuKeys.progress, menuKeys.settings, menuKeys.quit}
}

// describe returns the label of item's choice, what it does, and the line under
// the row: where its course stands or when it opens.
func (m *menu) describe(item menuItem) (label, desc, progress string) {
	if m.free(item) {
		return freeLabel, "key anything, see how it reads", "no prompts and no score"
	}
	c := item.materials[m.choice(item)]
	course := drill.Course{Skill: item.skill, Material: c.material}
	label = c.material.Label()
	if o := m.cfg.Progress.Opens(course); !o.Open() {
		return dimStyle.Render(label), fmt.Sprintf("opens at %s level %d", item.skill.Label(), o.Level),
			fmt.Sprintf("locked until characters reach level %d (now %d)", o.Level, o.Now)
	}
	return label, c.about, courseLine(m.cfg, course, m.cfg.Progress.Standing(course))
}

// keyerLines describes the send drill's keyer and its keys, and says why it
// is the tap paddle when the learner chose another.
func keyerLines(cfg *Config) []string {
	s := cfg.Settings
	kind := cfg.keyer()
	speed := ""
	if s.SendWPM != 0 {
		speed = fmt.Sprintf(" at %g WPM", s.SendWPM)
	}
	lines := []string{dimStyle.Render("keyer: ") + kind.Label() + dimStyle.Render(" on "+keyNames(s, kind)+speed)}
	if s.Keyer != kind {
		lines = append(lines, dimStyle.Render("Your keyer is set to "+s.Keyer.Label()+", but this terminal"),
			dimStyle.Render("doesn't report when you let go of a key."))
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
