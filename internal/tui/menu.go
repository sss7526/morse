package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
)

// presentation is how a drill shows its prompts. The order matches
// menuItems.
type presentation int

const (
	presentListen presentation = iota
	presentGroups
	presentPattern
	presentFlash
	presentSend
)

func (p presentation) kind() drill.Kind {
	switch p {
	case presentListen, presentGroups:
		return drill.Listen
	case presentSend:
		return drill.Send
	}
	return drill.Read
}

// hears reports whether the drill plays its prompts and asks what was heard.
func (p presentation) hears() bool {
	return p == presentListen || p == presentGroups
}

type menuItem struct {
	key     string
	present presentation
	name    string
	about   string
}

var menuItems = []menuItem{
	{"l", presentListen, "Listen", "hear a character, press its key"},
	{"g", presentGroups, "Groups", "hear groups of five characters, type them"},
	{"r", presentPattern, "Read", "see a character's pattern, press its key"},
	{"f", presentFlash, "Flash", "watch a lamp key a character, press its key"},
	{"s", presentSend, "Send", "see a character, key it"},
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
		return m, tea.Quit
	case "up", "k":
		m.selected = (m.selected + len(menuItems) - 1) % len(menuItems)
	case "down", "j":
		m.selected = (m.selected + 1) % len(menuItems)
	case "o":
		return newSettings(m.cfg), nil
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

func (m *menu) start(item menuItem) (screen, tea.Cmd) {
	if item.present.hears() && m.cfg.Sound == nil {
		m.notice = fmt.Sprintf("%s needs audio: %v", item.name, m.cfg.SoundError)
		return m, nil
	}
	if k := m.cfg.keyer(); item.present == presentSend && k != keyer.Straight && m.cfg.Sound == nil {
		m.notice = fmt.Sprintf("The %s needs audio to time its elements: %v", k.Label(), m.cfg.SoundError)
		return m, nil
	}
	d, err := newDrill(m.cfg, item.present)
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
		rec := m.cfg.Progress.Record(item.present.kind(), koch.LCWO)
		line := fmt.Sprintf("%s%s  %-7s %s", cursor, keyStyle.Render(strings.ToUpper(item.key)), item.name, dimStyle.Render(item.about))
		rows = append(rows, line, "      "+dimStyle.Render(progressLine(rec.Course)))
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
	rows = append(rows, dimStyle.Render(fmt.Sprintf("%s   %s per session", speed, plural(s.Session, "answer"))),
		dimStyle.Render("Listen and Groups share progress, as do Read and Flash"))
	if m.cfg.Sound == nil {
		rows = append(rows, badStyle.Render(fmt.Sprintf("No audio: %v", m.cfg.SoundError)))
	}
	if m.notice != "" {
		rows = append(rows, badStyle.Render(m.notice))
	}
	rows = append(rows, "", dimStyle.Render("L G R F S start   O settings   up/down and enter select   Q quit"))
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

// progressLine summarizes a course: level, characters, and accuracy over the
// promotion window.
func progressLine(c koch.Progress) string {
	chars := string(c.Characters())
	right, total := c.Accuracy()
	window := fmt.Sprintf("last %d: %s", total, drill.Percent(right, total))
	if total == 0 {
		window = "no answers at this level"
	}
	if c.Complete() {
		window += ", course complete"
	}
	return fmt.Sprintf("level %d of %d  %s  (%s)", c.Level, len([]rune(c.Order)), spaced(chars), window)
}

func spaced(s string) string {
	return strings.Join(strings.Split(s, ""), " ")
}
