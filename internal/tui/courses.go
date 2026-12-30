package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/stats"
)

// courseRows is how many courses the list shows at once.
const courseRows = 16

// levels draw a share of right answers, from half or less to all of them.
var levels = []rune("▁▂▃▄▅▆▇█")

// courseList is the list of courses with a selected row.
type courseList struct {
	courses       []stats.Course
	selected, top int
}

// move selects the row by steps away and scrolls it into view.
func (l *courseList) move(by int) {
	n := len(l.courses)
	if n == 0 {
		return
	}
	l.selected = (l.selected + by + n) % n
	l.top = min(max(l.top, l.selected-courseRows+1), l.selected)
}

// line returns the line of the selected row in view, under the headings.
func (l *courseList) line() int { return 1 + l.selected - l.top }

func (l *courseList) view(cfg *Config) string {
	const layout = "%-23s%-10s%-17s%5s%11s  %s"
	rows := []string{dimStyle.Render(fmt.Sprintf(layout, "  course", "level", fmt.Sprintf("last %d sessions", stats.RecentSessions), "score", "time", "last"))}
	for i, c := range l.courses[l.top:min(l.top+courseRows, len(l.courses))] {
		cursor := "  "
		if l.top+i == l.selected {
			cursor = titleStyle.Render("> ")
		}
		s := cfg.Progress.Standing(c.Course)
		level := "-"
		if s.Level > 0 {
			level = fmt.Sprintf("%2d of %d", s.Level, utf8.RuneCountInString(s.Order))
		}
		// The cursor takes the first two columns.
		row := fmt.Sprintf(layout, "  "+c.Skill.Label()+" "+c.Material.Label(), level, scoreBars(c.Scores),
			percent(s.Accuracy()), practiceTime(c.Practiced), daysAgo(c.DaysAgo))
		rows = append(rows, cursor+row[2:])
	}
	if n := len(l.courses); n > courseRows {
		rows = append(rows, rowsShown(l.top, courseRows, n))
	}
	return strings.Join(rows, "\n")
}

// scoreBars draws a bar for each score. The small addition keeps a score on
// a bar's lower bound, such as 6 of 7, from falling under it in floating point.
func scoreBars(scores []float64) string {
	bars := make([]rune, len(scores))
	for i, s := range scores {
		bars[i] = levels[max(int((s-0.5)*2*float64(len(levels)-1)+1e-9), 0)]
	}
	return string(bars)
}

func daysAgo(n int) string {
	switch n {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	}
	if n >= 2*365 {
		return fmt.Sprintf("%d years ago", n/365)
	}
	return fmt.Sprintf("%d days ago", n)
}
