package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dustin/go-humanize/english"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
)

// charRows is the most characters a column of the results holds, so a
// session over all 42 of the phrases course fits a 24-line terminal, unlocks
// included; a failed save adds a line.
const charRows = 14

type results struct {
	cfg     *Config
	summary drill.Summary
	status  string
}

func newResults(cfg *Config, summary drill.Summary, status string) *results {
	if err := cfg.Log.Err(); err != nil {
		status = strings.TrimSpace(fmt.Sprintf("%s\nThe log stopped: %v", status, err))
	}
	return &results{cfg: cfg, summary: summary, status: status}
}

func (r *results) init() tea.Cmd { return nil }

func (r *results) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok || press.IsRepeat {
		return r, nil
	}
	switch {
	case key.Matches(press, resultsKeys.menu):
		return newMenu(r.cfg, r.summary.Course.Skill), nil
	case key.Matches(press, resultsKeys.quit):
		return r, tea.Quit
	}
	return r, nil
}

func (r *results) view() string {
	s := r.summary
	noun, counts := s.Course.Material.Noun(), s.Course.Material.Counts()
	right := "correct"
	if counts != "answer" {
		right = answered(s.Course.Skill) + " right"
	}
	rows := []string{
		titleStyle.Render(title(s.Course) + " session"),
		"",
		fmt.Sprintf("%s, %d %s (%s)", count(s.Answers, counts), s.Correct, right, percent(s.Correct, s.Answers)),
	}
	switch {
	case s.Items > 0 && noun != counts:
		rows = append(rows, fmt.Sprintf("%s, %d %s without an error", count(s.Items, noun), s.FullItems, answered(s.Course.Skill)))
	case s.Items == 0 && s.Correct > 0:
		rows = append(rows, fmt.Sprintf("mean response %.2f s %s", s.MeanResponse.Seconds(), responseFrom(s.Course.Skill)))
	}
	if len(s.Chars) > 0 {
		rows = append(rows, "", charColumns(s.Chars))
	}
	rows = append(rows, "")
	if len(s.Unlocked) > 0 {
		rows = append(rows, unlockedLine(s.Unlocked))
	}
	rows = append(rows, dimStyle.Render(courseLine(r.cfg, s.Course, s.Standing)))
	if r.status != "" {
		rows = append(rows, badStyle.Render(r.status))
	}
	rows = append(rows, "", helpLine(r.cfg.columns(), resultsKeys.menu, resultsKeys.quit))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// responseFrom says where a drill's response time starts.
func responseFrom(skill drill.Skill) string {
	switch skill {
	case drill.Read:
		return "after the pattern appeared"
	case drill.Send:
		return "from the character appearing to the first key press"
	}
	return "after the character ended"
}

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
			labelWidth = max(labelWidth, lipgloss.Width(code.Label(c.Text)))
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
	label := lipgloss.PlaceHorizontal(labelWidth, lipgloss.Left, code.Label(c.Text))
	return fmt.Sprintf("%s  %s  %d/%d", keyStyle.Render(label), bar, c.Correct, c.Answers)
}

// count writes n and noun, as in "1 answer" or "1200 answers". The number
// stays plain, as the drill header writes it.
func count(n int, noun string) string {
	return fmt.Sprintf("%d %s", n, english.PluralWord(n, noun, ""))
}

// percent writes correct out of total as a whole percentage, rounded down,
// or "-" before any answer.
func percent(correct, total int) string {
	if total == 0 {
		return "-"
	}
	return fmt.Sprintf("%d%%", correct*100/total)
}
