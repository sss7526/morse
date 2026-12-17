package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/update"
)

// presentation is how a drill shows its prompts. The order matches
// menuItems.
type presentation int

const (
	presentListen presentation = iota
	presentPattern
	presentFlash
	presentSend
)

func (p presentation) kind() drill.Kind {
	switch p {
	case presentListen:
		return drill.Listen
	case presentFlash:
		return drill.Flash
	case presentSend:
		return drill.Send
	}
	return drill.Read
}

// material returns the field of m that holds the material p plays.
func (p presentation) material(m *store.Materials) *drill.Material {
	switch p {
	case presentListen:
		return &m.Listen
	case presentPattern:
		return &m.Read
	case presentFlash:
		return &m.Flash
	}
	return &m.Send
}

type menuItem struct {
	key     string
	present presentation
	name    string
	// materials lists what the row offers, characters first.
	materials []materialChoice
}

// materialWidth fits the longest material label, so the descriptions line up.
const materialWidth = len("Abbreviations")

type materialChoice struct {
	material drill.Material
	about    string
}

var menuItems = []menuItem{
	{"l", presentListen, "Listen", []materialChoice{
		{drill.Characters, "hear a character, press its key"},
		{drill.Groups, "hear groups of five characters, type them"},
		{drill.Prosigns, "hear a prosign, type its letters"},
		{drill.Words, "hear a word, type it"},
		{drill.Callsigns, "hear a callsign, type it"},
		{drill.MyCalls, "hear your callsigns, type them"},
		{drill.QCodes, "hear a Q-code, type it"},
		{drill.Abbreviations, "hear an abbreviation, type it"},
	}},
	{"r", presentPattern, "Read", []materialChoice{{drill.Characters, "see a character's pattern, press its key"}}},
	{"f", presentFlash, "Flash", []materialChoice{
		{drill.Characters, "watch a lamp key a character, press its key"},
		{drill.Groups, "watch a lamp key five characters, type them"},
	}},
	{"s", presentSend, "Send", []materialChoice{
		{drill.Characters, "see a character, key it"},
		{drill.Groups, "see five characters, key them"},
		{drill.Prosigns, "see a prosign, key it as one character"},
		{drill.Words, "see a word, key it"},
		{drill.Callsigns, "see a callsign, key it"},
		{drill.MyCalls, "see your callsigns, key them"},
		{drill.QCodes, "see a Q-code, key it"},
		{drill.Abbreviations, "see an abbreviation, key it"},
	}},
}

// Materials returns the materials the menu offers in mode k, in menu order:
// the only materials whose courses k plays.
func Materials(k drill.Kind) []drill.Material {
	var materials []drill.Material
	for _, item := range menuItems {
		if item.present.kind() != k {
			continue
		}
		for _, c := range item.materials {
			if !slices.Contains(materials, c.material) {
				materials = append(materials, c.material)
			}
		}
	}
	return materials
}

// title names a drill: its skill, and its material when that is not
// characters.
func title(p presentation, m drill.Material) string {
	name := menuItems[p].name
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
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q", "esc":
		// A held key arrives here from the screen it closed.
		if key.IsRepeat {
			return m, nil
		}
		return m, tea.Quit
	case "up", "k":
		m.selected = (m.selected + len(menuItems) - 1) % len(menuItems)
	case "down", "j":
		m.selected = (m.selected + 1) % len(menuItems)
	case "o":
		return newSettings(m.cfg), nil
	case "left", "right":
		m.cycle(key.String() == "right")
	case "enter", "space":
		return m.start(menuItems[m.selected])
	default:
		for i, item := range menuItems {
			if key.String() == item.key {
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
	chosen := *item.present.material(&m.cfg.Settings.Materials)
	for i, c := range item.materials {
		if c.material == chosen {
			return i
		}
	}
	return 0
}

// cycle moves the selected row to its next or previous material and saves
// the choice. No flag sets materials, so the run and the file always agree.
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
	*item.present.material(&m.cfg.Settings.Materials) = next
	*item.present.material(&m.cfg.Saved.Materials) = next
	m.notice = ""
	if m.cfg.SaveSettings != nil {
		if err := m.cfg.SaveSettings(m.cfg.Saved); err != nil {
			m.notice = "settings not saved: " + err.Error()
		}
	}
}

// characterLevel returns the level of item's character course: the level a
// new course starts at when the file has none.
func (m *menu) characterLevel(item menuItem) int {
	r := m.cfg.Progress.Find(drill.Course{Kind: item.present.kind(), Material: drill.Characters})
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
		m.notice = fmt.Sprintf("%s open when %s characters reach level %d.", material.Label(), item.name, level)
		return m, nil
	}
	if material == drill.MyCalls && m.cfg.Settings.Calls().Empty() {
		m.notice = "Add your callsign or a contact in settings first: press O."
		return m, nil
	}
	if item.present == presentListen && m.cfg.Sound == nil {
		m.notice = fmt.Sprintf("Listen needs audio: %v", m.cfg.SoundError)
		return m, nil
	}
	if k := m.cfg.keyer(); item.present == presentSend && k != keyer.Straight && m.cfg.Sound == nil {
		m.notice = fmt.Sprintf("The %s needs audio to time its elements: %v", k.Label(), m.cfg.SoundError)
		return m, nil
	}
	d, err := newDrill(m.cfg, item.present, material)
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
		course := drill.Course{Kind: item.present.kind(), Material: c.material}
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
		about, progress := c.about, progressLine(rec.Course)
		if c.material == drill.MyCalls {
			progress = callsLine(m.cfg.Settings.Calls(), rec.Course)
		}
		if level, open := m.opens(item, c.material); !open {
			label = dimStyle.Render(label)
			about = fmt.Sprintf("opens at %s level %d", item.name, level)
			progress = fmt.Sprintf("locked until characters reach level %d (now %d)", level, m.characterLevel(item))
		}
		line := fmt.Sprintf("%s%s  %-7s %s %s %s%s  %s", cursor, keyStyle.Render(strings.ToUpper(item.key)), item.name,
			left, label, right, pad, dimStyle.Render(about))
		rows = append(rows, line, "      "+dimStyle.Render(progress))
		if item.present == presentSend {
			for _, l := range keyerLines(m.cfg) {
				rows = append(rows, "      "+l)
			}
		}
	}
	rows = append(rows, "")
	s := m.cfg.Settings
	speed := fmt.Sprintf("%g WPM", s.WPM)
	if s.FWPM > 0 && s.FWPM < s.WPM {
		speed += fmt.Sprintf(", Farnsworth %g WPM", s.FWPM)
	}
	rows = append(rows, dimStyle.Render(fmt.Sprintf("%s   %s per session", speed, plural(s.Session, "answer"))))
	if m.cfg.Sound == nil {
		rows = append(rows, badStyle.Render(fmt.Sprintf("No audio: %v", m.cfg.SoundError)))
	}
	if m.notice != "" {
		rows = append(rows, badStyle.Render(m.notice))
	}
	if m.cfg.Settings.UpdateCheck && m.cfg.NewerVersion != "" {
		rows = append(rows, goodStyle.Render(fmt.Sprintf("morse %s is out: %s", m.cfg.NewerVersion, update.PageURL)))
	}
	rows = append(rows, "", dimStyle.Render("L R F S start   up/down select   left/right material   O settings   Q quit"))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// keyerLines describes the send drill's keyer and its keys, and why the
// keyers that need key releases are unavailable when they are.
func keyerLines(cfg *Config) []string {
	s := cfg.Settings
	kind := cfg.keyer()
	keys := fmt.Sprintf("%s dit  %s dah", keyName(s.DitKey), keyName(s.DahKey))
	if kind == keyer.Straight {
		keys = keyName(s.StraightKey)
	}
	lines := []string{dimStyle.Render("keyer: ") + kind.Label() + dimStyle.Render(" on "+keys)}
	if !cfg.Releases {
		lines = append(lines, dimStyle.Render("Straight key and iambic need key release events,"),
			dimStyle.Render("and this terminal has sent none."))
	}
	return lines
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
	window := fmt.Sprintf("last %d: %s", total, drill.Percent(right, total))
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

// labels shows chars with spaces between.
func labels(chars []rune) string {
	out := make([]string, len(chars))
	for i, r := range chars {
		out[i] = code.Label(string(r))
	}
	return strings.Join(out, " ")
}
