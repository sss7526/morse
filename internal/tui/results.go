package tui

import (
	"cmp"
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
	top     int // the first line shown in the compact layout
}

func newResults(cfg *Config, summary drill.Summary, status string) *results {
	if err := cfg.Log.Err(); err != nil {
		status = strings.TrimSpace(fmt.Sprintf("%s\nThe log stopped: %v", status, err))
	}
	return &results{cfg: cfg, summary: summary, status: status}
}

func (r *results) init() tea.Cmd {
	s := r.summary
	r.cfg.say("Session over", count(s.Answers, "answer"))
	if s.Answers > 0 {
		r.cfg.say(fmt.Sprintf("%d correct, %s", s.Correct, percent(s.Correct, s.Answers)))
	}
	if len(s.Unlocked) > 0 {
		r.cfg.say("Unlocked " + spokenChars(s.Unlocked))
	}
	r.cfg.say(spokenLevel(r.cfg, s.Course, s.Standing), r.status, "Enter opens the menu")
	return nil
}

func (r *results) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok || repeats(press, upKey, downKey) {
		return r, nil
	}
	switch {
	case key.Matches(press, upKey):
		r.scroll(-1)
	case key.Matches(press, downKey):
		r.scroll(1)
	case key.Matches(press, resultsKeys.menu):
		return newMenu(r.cfg, r.summary.Course.Skill), nil
	case key.Matches(press, resultsKeys.quit):
		return r, tea.Quit
	}
	return r, nil
}

// scroll moves the compact layout's text by lines, as far as its ends.
func (r *results) scroll(by int) {
	if r.cfg.compact() {
		lines, height, _ := r.compactLines()
		r.top = clamp(r.top+by, 0, len(lines)-height)
	}
}

func (r *results) view() (string, *tea.Cursor) {
	if r.cfg.compact() {
		lines, height, help := r.compactLines()
		return lipgloss.JoinVertical(lipgloss.Left, window(lines, r.cfg.columns(), height, r.top), help), nil
	}
	s := r.summary
	rows := append([]string{titleStyle.Render(title(s.Course) + " session"), ""}, r.scores()...)
	if len(s.Chars) > 0 {
		rows = append(rows, "", charColumns(s.Chars))
	}
	rows = append(append(rows, ""), r.standing()...)
	rows = append(rows, "", helpLine(r.cfg.columns(), r.help()...))
	return lipgloss.JoinVertical(lipgloss.Left, rows...), nil
}

// compactLines returns the lines of the compact layout, how many the window
// shows, and the key help under them. The characters come last, the weakest
// first.
func (r *results) compactLines() (lines []string, height int, help string) {
	s, width := r.summary, r.cfg.columns()
	rows := append([]string{titleStyle.Render(title(s.Course) + " session")}, r.scores()...)
	rows = append(rows, r.standing()...)
	if len(s.Chars) > 0 {
		rows = append(rows, "", flow(charScores(s.Chars), "   ", width))
	}
	lines = strings.Split(lipgloss.Wrap(strings.Join(rows, "\n"), width, ""), "\n")
	help = helpLine(width, r.help()...)
	switch rest := r.cfg.height - len(lines) - lipgloss.Height(help); {
	case rest > 0:
		lines = append(lines, "")
	case rest < 0:
		help = helpLine(width, append([]key.Binding{resultsKeys.scroll}, r.help()...)...)
	}
	return lines, min(len(lines), max(1, r.cfg.height-lipgloss.Height(help))), help
}

func (r *results) help() []key.Binding { return []key.Binding{resultsKeys.menu, resultsKeys.quit} }

// scores returns the lines that total the session.
func (r *results) scores() []string {
	s := r.summary
	noun, counts := s.Course.Material.Noun(), s.Course.Material.Counts()
	right := "correct"
	if counts != "answer" {
		right = answered(s.Course.Skill) + " right"
	}
	rows := []string{fmt.Sprintf("%s, %d %s (%s)", count(s.Answers, counts), s.Correct, right, percent(s.Correct, s.Answers))}
	switch {
	case s.Items > 0 && noun != counts:
		rows = append(rows, fmt.Sprintf("%s, %d %s without an error", count(s.Items, noun), s.FullItems, answered(s.Course.Skill)))
	case s.Items == 0 && s.MeanResponse > 0:
		rows = append(rows, fmt.Sprintf("mean response %.2f s %s", s.MeanResponse.Seconds(), responseFrom(s.Course.Skill)))
	}
	return rows
}

// standing returns the lines on where the course stands after the session, and
// the errors met on the way.
func (r *results) standing() []string {
	s := r.summary
	var rows []string
	if len(s.Unlocked) > 0 {
		rows = append(rows, unlockedLine(s.Unlocked))
	}
	rows = append(rows, dimStyle.Render(courseLine(r.cfg, s.Course, s.Standing)))
	if r.status != "" {
		rows = append(rows, badStyle.Render(r.status))
	}
	return rows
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

// charScores returns each character with its score, the weakest first.
func charScores(chars []drill.CharSummary) []string {
	weakest := slices.SortedStableFunc(slices.Values(chars), func(a, b drill.CharSummary) int {
		return cmp.Compare(a.Correct*b.Answers, b.Correct*a.Answers)
	})
	scores := make([]string, len(weakest))
	for i, c := range weakest {
		scores[i] = fmt.Sprintf("%s %d/%d", keyStyle.Render(code.Label(c.Text)), c.Correct, c.Answers)
	}
	return scores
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
