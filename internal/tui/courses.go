package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/drill"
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
		if c.Material != drill.MyCalls {
			level = fmt.Sprintf("%2d of %d", s.Level, utf8.RuneCountInString(s.Order))
		}
		// The cursor takes the first two columns.
		row := fmt.Sprintf(layout, "  "+c.Skill.Label()+" "+c.Material.Label(), level, scoreBars(c.Scores),
			percent(s.Accuracy()), practiceTime(c.Practiced), daysAgo(c.DaysAgo))
		rows = append(rows, cursor+row[2:])
	}
	if n := len(l.courses); n > courseRows {
		rows = append(rows, dimStyle.Render(fmt.Sprintf("  %d to %d of %d", l.top+1, l.top+courseRows, n)))
	}
	return strings.Join(rows, "\n")
}

// scoreBars draws a bar for each score.
func scoreBars(scores []float64) string {
	bars := make([]rune, len(scores))
	for i, s := range scores {
		bars[i] = levels[max(int((s-0.5)*2*float64(len(levels)-1)), 0)]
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
	return fmt.Sprintf("%d days ago", n)
}
