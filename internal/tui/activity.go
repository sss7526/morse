package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/stats"
)

// dayBars draw a calendar day by its practice: the last one whose least time
// the day reaches. They differ by height, so they read without color.
var dayBars = []struct {
	glyph string
	least time.Duration
}{{"▂", 1}, {"▄", 5 * time.Minute}, {"▆", 15 * time.Minute}, {"█", 30 * time.Minute}}

// activityPage draws the calendar, the totals and the streak.
func activityPage(a stats.Activity) string {
	return lipgloss.JoinVertical(lipgloss.Left,
		calendar(a.Calendar),
		dimStyle.Render("     · none   ▂ under 5 min   ▄ under 15   ▆ under 30   █ 30 or more"),
		"",
		totalsTable(a),
		"",
		streakLine(a))
}

// calendar draws days, which start on a Monday, as a column for each week
// under the names of the months.
func calendar(days []stats.Day) string {
	rows := make([]string, 7)
	for i, d := range days {
		glyph := dimStyle.Render("·")
		for _, s := range dayBars {
			if d.Practiced >= s.least {
				glyph = goodStyle.Render(s.glyph)
			}
		}
		if i < 7 {
			rows[i] = dimStyle.Render(d.Date.Format("Mon")) + " "
		}
		rows[i%7] += " " + glyph
	}
	return dimStyle.Render(monthNames(days)) + "\n" + strings.Join(rows, "\n")
}

// monthNames puts each month's name over the first week that starts in it. A
// name that would run into the next is left out.
func monthNames(days []stats.Day) string {
	var line strings.Builder
	for i := 0; i < len(days); i += 7 {
		month := days[i].Date.Month()
		if i > 0 && month == days[i-7].Date.Month() || i+7 < len(days) && month != days[i+7].Date.Month() {
			continue
		}
		line.WriteString(strings.Repeat(" ", 5+2*(i/7)-line.Len()) + days[i].Date.Format("Jan"))
	}
	return line.String()
}

func totalsTable(a stats.Activity) string {
	const layout = "%-14s%12s%12s%12s"
	row := func(label string, value func(stats.Totals) string) string {
		return fmt.Sprintf(layout, label, value(a.ThisWeek), value(a.LastWeek), value(a.AllTime))
	}
	number := func(n func(stats.Totals) int) func(stats.Totals) string {
		return func(t stats.Totals) string { return fmt.Sprint(n(t)) }
	}
	return strings.Join([]string{
		dimStyle.Render(fmt.Sprintf(layout, "", "this week", "last week", "all time")),
		row("days practiced", number(func(t stats.Totals) int { return t.Days })),
		row("time", func(t stats.Totals) string { return practiceTime(t.Practiced) }),
		row("sessions", number(func(t stats.Totals) int { return t.Sessions })),
		row("answers", number(func(t stats.Totals) int { return t.Answers })),
		row("levels gained", number(func(t stats.Totals) int { return t.Levels })),
	}, "\n")
}

func streakLine(a stats.Activity) string {
	if a.Streak == 0 {
		return fmt.Sprintf("Longest run: %s in a row", count(a.Longest, "day"))
	}
	return fmt.Sprintf("%s in a row, longest %d", count(a.Streak, "day"), a.Longest)
}

// practiceTime writes d in minutes, from an hour on in hours and minutes, and
// from 100 hours on in hours.
func practiceTime(d time.Duration) string {
	minutes := int(d.Minutes())
	switch {
	case d > 0 && minutes == 0:
		return "< 1 min"
	case minutes < 60:
		return fmt.Sprintf("%d min", minutes)
	case minutes >= 100*60:
		return fmt.Sprintf("%d h", minutes/60)
	}
	return fmt.Sprintf("%d h %02d m", minutes/60, minutes%60)
}
