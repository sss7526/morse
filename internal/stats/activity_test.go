package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
)

func TestActivitySumsWeeks(t *testing.T) {
	now := time.Date(2026, 12, 16, 20, 0, 0, 0, berlin(t)) // A Wednesday.
	unlocks := sitting(listen, now.AddDate(0, 0, -1))
	unlocks.Next = 4
	refit := sitting(listen, now.AddDate(0, 0, -40))
	refit.Level, refit.Next = 9, 8
	sittings := []store.SittingTotal{
		refit,
		sitting(listen, time.Date(2026, 12, 7, 0, 5, 0, 0, berlin(t))),   // Last Monday, and Sunday in UTC.
		sitting(send, time.Date(2026, 12, 13, 23, 55, 0, 0, berlin(t))),  // Last Sunday.
		sitting(listen, time.Date(2026, 12, 14, 0, 5, 0, 0, berlin(t))),  // This Monday.
		sitting(listen, time.Date(2026, 12, 14, 12, 0, 0, 0, berlin(t))), // Again.
		unlocks,
	}

	a := NewActivity(sittings, now)

	assert.Equal(t, Totals{Days: 2, Sessions: 3, Answers: 150, Levels: 2, Practiced: 15 * time.Minute}, a.ThisWeek)
	assert.Equal(t, Totals{Days: 2, Sessions: 2, Answers: 100, Practiced: 10 * time.Minute}, a.LastWeek)
	assert.Equal(t, Totals{Days: 5, Sessions: 6, Answers: 300, Levels: 2, Practiced: 30 * time.Minute}, a.AllTime,
		"a course moved to a lower level gained none")
}

func TestActivityCalendar(t *testing.T) {
	now := time.Date(2026, 12, 16, 20, 0, 0, 0, berlin(t))
	twice := time.Date(2026, 10, 25, 9, 0, 0, 0, berlin(t)) // The clocks change.
	sittings := []store.SittingTotal{sitting(listen, now.AddDate(-1, 0, 0)), sitting(listen, twice), sitting(send, twice.Add(time.Hour)), sitting(send, now)}

	days := NewActivity(sittings, now).Calendar

	require.Len(t, days, 7*(CalendarWeeks-1)+3)
	assert.Equal(t, time.Monday, days[0].Date.Weekday())
	assert.Equal(t, time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), days[len(days)-1].Date)
	practiced := map[string]time.Duration{}
	for i, d := range days {
		if i > 0 {
			assert.Equal(t, day, d.Date.Sub(days[i-1].Date))
		}
		if d.Practiced > 0 {
			practiced[d.Date.Format(time.DateOnly)] = d.Practiced
		}
	}
	assert.Equal(t, map[string]time.Duration{"2026-10-25": 10 * time.Minute, "2026-12-16": 5 * time.Minute}, practiced)
}

func TestActivityStreaks(t *testing.T) {
	now := time.Date(2026, 10, 27, 20, 0, 0, 0, berlin(t)) // Two days after a clock change.
	for name, tc := range map[string]struct {
		daysAgo         []int
		streak, longest int
	}{
		"none":                {nil, 0, 0},
		"today":               {[]int{0, 0}, 1, 1},
		"through today":       {[]int{4, 3, 2, 1, 0}, 5, 5},
		"through yesterday":   {[]int{3, 2, 1}, 3, 3},
		"ended two days ago":  {[]int{4, 3, 2}, 0, 3},
		"longer one before":   {[]int{9, 8, 7, 6, 1, 0}, 2, 4},
		"a sitting in future": {[]int{0, -1}, 1, 2},
	} {
		var sittings []store.SittingTotal
		for _, d := range tc.daysAgo {
			sittings = append(sittings, sitting(listen, now.AddDate(0, 0, -d)))
		}

		a := NewActivity(sittings, now)

		assert.Equal(t, tc.streak, a.Streak, name)
		assert.Equal(t, tc.longest, a.Longest, name)
	}
}
