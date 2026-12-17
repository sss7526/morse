package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
)

type results struct {
	cfg      *Config
	summary  drill.Summary
	present  presentation
	material drill.Material
	status   string
}

func newResults(cfg *Config, summary drill.Summary, present presentation, material drill.Material, status string) *results {
	return &results{cfg: cfg, summary: summary, present: present, material: material, status: status}
}

func (r *results) init() tea.Cmd { return nil }

func (r *results) update(msg tea.Msg) (screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || key.IsRepeat {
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
		titleStyle.Render(title(r.present, r.material) + " session"),
		"",
		fmt.Sprintf("%s, %d correct (%s)", plural(s.Answers, "answer"), s.Correct, drill.Percent(s.Correct, s.Answers)),
	}
	switch {
	case r.material.Whole():
		rows[2] = fmt.Sprintf("%s, %d %s right (%s)", plural(s.Answers, r.material.Noun()), s.Correct, answered(r.present), drill.Percent(s.Correct, s.Answers))
	case s.Items > 0:
		rows = append(rows, fmt.Sprintf("%s, %d %s without an error", plural(s.Items, "group"), s.FullItems, answered(r.present)))
	case s.Correct > 0:
		rows = append(rows, fmt.Sprintf("mean response %.2f s %s", s.MeanResponse.Seconds(), responseFrom(r.present)))
	}
	if len(s.Chars) > 0 {
		rows = append(rows, "", charColumns(s.Chars))
	}
	rows = append(rows, "")
	if len(s.Unlocked) > 0 {
		rows = append(rows, goodStyle.Render("Unlocked "+labels(s.Unlocked)))
	}
	course := progressLine(s.Course)
	if r.material == drill.MyCalls {
		course = callsLine(r.cfg.Settings.Calls(), s.Course)
	}
	rows = append(rows, dimStyle.Render(course))
	if r.status != "" {
		rows = append(rows, badStyle.Render(r.status))
	}
	rows = append(rows, "", dimStyle.Render("Enter menu   Q quit"))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// responseFrom says where a drill's response time starts.
func responseFrom(p presentation) string {
	switch p {
	case presentPattern:
		return "after the pattern appeared"
	case presentSend:
		return "from the character appearing to the first key press"
	}
	return "after the character ended"
}

// charRows is the most characters a column of the results holds, so a
// session over all 41 fits a 24-line terminal, unlocks included; a failed
// save adds a line.
const charRows = 14

// charColumns lays out a row for each character, top to bottom in columns
// of at most charRows, with 20-cell bars in one column and 10-cell bars in
// more, so three columns fit 80 columns. Labels pad to the widest in their
// column.
func charColumns(chars []drill.CharSummary) string {
	columns := (len(chars) + charRows - 1) / charRows
	perColumn := (len(chars) + columns - 1) / columns
	bar := 20
	if columns > 1 {
		bar = 10
	}
	var blocks []string
	for column := range slices.Chunk(chars, perColumn) {
		labelWidth := 0
		for _, c := range column {
			labelWidth = max(labelWidth, len(code.Label(c.Text)))
		}
		lines := make([]string, len(column))
		for i, c := range column {
			lines[i] = charRow(c, labelWidth, bar)
		}
		if len(blocks) > 0 {
			blocks = append(blocks, "    ")
		}
		blocks = append(blocks, lipgloss.JoinVertical(lipgloss.Left, lines...))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
}

// charRow draws one character's accuracy as a bar of width cells, after its
// label padded to labelWidth.
func charRow(c drill.CharSummary, labelWidth, width int) string {
	filled := width * c.Correct / c.Answers
	bar := goodStyle.Render(strings.Repeat("█", filled)) + dimStyle.Render(strings.Repeat("░", width-filled))
	label := fmt.Sprintf("%-*s", labelWidth, code.Label(c.Text))
	return fmt.Sprintf("%s  %s  %d/%d", keyStyle.Render(label), bar, c.Correct, c.Answers)
}
