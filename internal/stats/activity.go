package stats

import (
	"time"

	"github.com/sss7526/morse/internal/store"
)

// CalendarWeeks is how many weeks an Activity's calendar covers, the current
// one included.
const CalendarWeeks = 26

// Day is the practice of one day.
type Day struct {
	Date      time.Time
	Practiced time.Duration
}

// Totals adds up the sittings of a period. Days counts the days that have one,
// and Levels the characters they unlocked.
type Totals struct {
	Days, Sessions, Answers, Levels int
	Practiced                       time.Duration
}

// Activity is a learner's practice over all courses.
type Activity struct {
	// Calendar holds every day of CalendarWeeks weeks, from a Monday to today.
	Calendar                    []Day
	ThisWeek, LastWeek, AllTime Totals
	// Streak is the run of days with practice that ends today, or yesterday
	// while today has none, and Longest the longest run.
	Streak, Longest int
}

// NewActivity sums up sittings as of now.
func NewActivity(sittings []store.SittingTotal, now time.Time) Activity {
	today := dateOf(now, now.Location())
	week := monday(today)
	perDay := map[time.Time]Totals{}
	for _, s := range sittings {
		date := dateOf(s.Started, now.Location())
		t := perDay[date]
		t.Days = 1
		t.Sessions++
		t.Answers += s.Answers
		t.Levels += max(s.Next-s.Level, 0)
		t.Practiced += s.Practiced
		perDay[date] = t
	}
	a := Activity{}
	for date, t := range perDay {
		a.AllTime.add(t)
		switch monday(date) {
		case week:
			a.ThisWeek.add(t)
		case week.AddDate(0, 0, -7):
			a.LastWeek.add(t)
		}
	}
	for date := week.AddDate(0, 0, -7*(CalendarWeeks-1)); !date.After(today); date = date.AddDate(0, 0, 1) {
		a.Calendar = append(a.Calendar, Day{date, perDay[date].Practiced})
	}
	a.Streak, a.Longest = streaks(perDay, today)
	return a
}

func (t *Totals) add(o Totals) {
	t.Days += o.Days
	t.Sessions += o.Sessions
	t.Answers += o.Answers
	t.Levels += o.Levels
	t.Practiced += o.Practiced
}

// streaks returns the run of days in days that ends today or yesterday, and
// the longest run.
func streaks(days map[time.Time]Totals, today time.Time) (current, longest int) {
	run := func(last time.Time) int {
		n := 0
		for days[last].Days > 0 {
			n++
			last = last.AddDate(0, 0, -1)
		}
		return n
	}
	current = run(today)
	if current == 0 {
		current = run(today.AddDate(0, 0, -1))
	}
	for date := range days {
		if days[date.AddDate(0, 0, 1)].Days == 0 {
			longest = max(longest, run(date))
		}
	}
	return current, longest
}
