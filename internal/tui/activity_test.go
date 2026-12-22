package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/testutil"
)

// calendarFrom returns weeks weeks of days from start without practice.
func calendarFrom(start time.Time, weeks int) []stats.Day {
	days := make([]stats.Day, 7*weeks)
	for i := range days {
		days[i].Date = start.AddDate(0, 0, i)
	}
	return days
}

func TestActivityPage(t *testing.T) {
	days := calendarFrom(time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC), 4)
	for i, d := range []time.Duration{time.Second, 5*time.Minute - 1, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute, 3 * time.Hour} {
		days[7+i].Practiced = d
	}
	a := stats.Activity{
		Calendar: days[:23],
		ThisWeek: stats.Totals{Days: 2, Sessions: 6, Answers: 300, Levels: 1, Practiced: 30 * time.Minute},
		LastWeek: stats.Totals{Practiced: 20 * time.Second},
		AllTime:  stats.Totals{Days: 131, Sessions: 402, Answers: 20100, Levels: 58, Practiced: 29*time.Hour + 5*time.Minute + 59*time.Second},
		Streak:   1, Longest: 19,
	}

	assert.Equal(t, strings.Join([]string{
		"     Nov Dec",
		"Mon  · ▂ · ·",
		"Tue  · ▂ · ·",
		"Wed  · ▄ ·",
		"Thu  · ▆ ·",
		"Fri  · █ ·",
		"Sat  · █ ·",
		"Sun  · · ·",
		"     · none   ▂ under 5 min   ▄ under 15   ▆ under 30   █ 30 or more",
		"",
		"                 this week   last week    all time",
		"days practiced           2           0         131",
		"time                30 min     < 1 min   29 h 05 m",
		"sessions                 6           0         402",
		"answers                300           0       20100",
		"levels gained            1           0          58",
		"",
		"1 day in a row, longest 19",
	}, "\n"), trimRight(ansi.Strip(activityPage(a))))
}

func TestMonthNamesLeaveOutOneWithNoRoom(t *testing.T) {
	// Weeks start on 29 June and 6 July.
	line := monthNames(calendarFrom(time.Date(2026, 6, 29, 0, 0, 0, 0, time.UTC), 26))

	assert.Equal(t, "       Jul     Aug       Sep     Oct     Nov       Dec", line)
}

func TestStreakLineWithoutARun(t *testing.T) {
	assert.Equal(t, "Longest run: 3 days in a row", streakLine(stats.Activity{Longest: 3}))
	assert.Equal(t, "3 days in a row, longest 3", streakLine(stats.Activity{Streak: 3, Longest: 3}))
}

func TestActivityTakesTheDaysFromTheClock(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	h.store.sittings[0].Started = testutil.T0

	h.openOverview()

	assert.Contains(t, h.view(), "1 day in a row, longest 1")
}
