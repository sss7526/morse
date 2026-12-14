package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

// presentation is how a drill shows its prompts.
type presentation int

const (
	presentListen presentation = iota
	presentPattern
	presentFlash
)

func (p presentation) kind() drill.Kind {
	if p == presentListen {
		return drill.Listen
	}
	return drill.Read
}

type menuItem struct {
	key     string
	present presentation
	name    string
	about   string
}

var menuItems = []menuItem{
	{"l", presentListen, "Listen", "hear a character, press its key"},
	{"r", presentPattern, "Read", "see a character's pattern, press its key"},
	{"f", presentFlash, "Flash", "watch a lamp key a character, press its key"},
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
	if item.present == presentListen && m.cfg.Sound == nil {
		m.notice = fmt.Sprintf("Listen needs audio: %v", m.cfg.SoundError)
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
	}
	rows = append(rows, "")
	speed := fmt.Sprintf("%g WPM", m.cfg.Speed.WPM)
	if m.cfg.Speed.FWPM > 0 && m.cfg.Speed.FWPM < m.cfg.Speed.WPM {
		speed += fmt.Sprintf(", Farnsworth %g WPM", m.cfg.Speed.FWPM)
	}
	rows = append(rows, dimStyle.Render(fmt.Sprintf("%s   %d answers per session   Read and Flash share progress", speed, m.cfg.Session)))
	if m.cfg.Sound == nil {
		rows = append(rows, badStyle.Render(fmt.Sprintf("No audio: %v", m.cfg.SoundError)))
	}
	if m.notice != "" {
		rows = append(rows, badStyle.Render(m.notice))
	}
	rows = append(rows, "", dimStyle.Render("L R F start   up/down and enter select   Q quit"))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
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
