package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
)

type results struct {
	cfg     *Config
	summary drill.Summary
	status  string
}

func newResults(cfg *Config, summary drill.Summary, status string) *results {
	return &results{cfg: cfg, summary: summary, status: status}
}

func (r *results) init() tea.Cmd { return nil }

func (r *results) update(msg tea.Msg) (screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return r, nil
	}
	switch key.String() {
	case "enter", "esc", "space":
		return newMenu(r.cfg), nil
	case "q":
		return r, tea.Quit
	}
	return r, nil
}

func (r *results) view() string {
	s := r.summary
	rows := []string{
		titleStyle.Render(s.Kind.Label() + " session"),
		"",
		fmt.Sprintf("%d answers, %d correct (%s)", s.Answers, s.Correct, drill.Percent(s.Correct, s.Answers)),
	}
	if s.Correct > 0 {
		rows = append(rows, fmt.Sprintf("mean response %.2f s after the character ended", s.MeanResponse.Seconds()))
	}
	if len(s.Chars) > 0 {
		rows = append(rows, "")
		for _, c := range s.Chars {
			rows = append(rows, charRow(c))
		}
	}
	rows = append(rows, "")
	for _, u := range s.Unlocked {
		rows = append(rows, goodStyle.Render(fmt.Sprintf("Unlocked %c", u)))
	}
	rows = append(rows, dimStyle.Render(progressLine(s.Course)))
	if r.status != "" {
		rows = append(rows, badStyle.Render(r.status))
	}
	rows = append(rows, "", dimStyle.Render("Enter menu   Q quit"))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// charRow draws one character's accuracy as a 20-cell bar.
func charRow(c drill.CharSummary) string {
	const width = 20
	filled := width * c.Correct / c.Answers
	bar := goodStyle.Render(strings.Repeat("█", filled)) + dimStyle.Render(strings.Repeat("░", width-filled))
	return fmt.Sprintf("%s  %s  %d/%d", keyStyle.Render(c.Text), bar, c.Correct, c.Answers)
}
