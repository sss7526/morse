// Package stats computes what a learner's saved sittings and answers add up
// to. It takes the current time as an argument and never reads the clock.
//
// Days are the learner's own, in the current time's location, and a sitting
// belongs to the day it starts. A date is a time at midnight UTC whatever that
// location is, so dates differ by whole days across a clock change.
package stats

import "time"

const day = 24 * time.Hour

// dateOf returns the date t falls on in loc.
func dateOf(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// monday returns the date of the Monday that starts date's week.
func monday(date time.Time) time.Time {
	return date.AddDate(0, 0, -(int(date.Weekday())+6)%7)
}

// daysBetween returns how many days to is after from, two dates.
func daysBetween(from, to time.Time) int { return int(to.Sub(from) / day) }
