package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func TestSpanForReachesBackToTheFirstSitting(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 30, 0, 0, berlin(t)) // A Wednesday.
	for days, want := range map[int]Span{0: Days, 9: Days, 10: Weeks, 65: Weeks, 66: Months, 900: Months} {
		first := time.Date(2026, 12, 16-days, 0, 10, 0, 0, berlin(t))
		assert.Equal(t, want, SpanFor([]store.SittingTotal{sitting(listen, first), sitting(listen, now)}, 10, now), "%d days", days)
	}
	assert.Equal(t, Days, SpanFor(nil, 10, now))
}

func TestTrendStartsEachSpan(t *testing.T) {
	now := time.Date(2027, 3, 31, 12, 0, 0, 0, time.UTC) // A Wednesday.
	for span, want := range map[Span][]time.Time{
		Days:   {date(2027, 3, 29), date(2027, 3, 30), date(2027, 3, 31)},
		Weeks:  {date(2027, 3, 15), date(2027, 3, 22), date(2027, 3, 29)},
		Months: {date(2027, 1, 1), date(2027, 2, 1), date(2027, 3, 1)},
	} {
		var got []time.Time
		for _, p := range Trend(nil, nil, span, 3, now) {
			assert.Zero(t, p.Answers)
			got = append(got, p.From)
		}
		assert.Equal(t, want, got)
	}
}

func TestTrendUsesLocalDays(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, berlin(t))

	got := Trend([]store.SittingTotal{sitting(listen, time.Date(2026, 12, 16, 0, 30, 0, 0, berlin(t)))}, nil, Days, 2, now)

	assert.Zero(t, got[0].Answers, "the day it is in UTC")
	assert.Equal(t, 50, got[1].Answers)
}

func TestTrendSumsUpEachSpan(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, berlin(t))
	old := sitting(listen, now.AddDate(0, 0, -21))
	first := sitting(listen, now.AddDate(0, 0, -8))
	first.Speed, first.Noise, first.Next = timing.Speed{WPM: 20, FWPM: 12}, 0.5, 3
	second := sitting(listen, now.AddDate(0, 0, -7))
	second.Speed, second.Answers, second.Right, second.Level, second.Next = timing.Speed{WPM: 25}, 30, 30, 3, 4
	today := sitting(listen, now)
	answer := func(started time.Time, ms int) store.CharAnswer {
		return store.CharAnswer{Started: started.UTC(), Char: "K", Correct: ms > 0, Response: time.Duration(ms) * time.Millisecond}
	}
	answers := []store.CharAnswer{answer(old.Started, 5000), answer(first.Started, 900), answer(first.Started, 0), answer(second.Started, 500), answer(second.Started, 400)}

	got := Trend([]store.SittingTotal{old, first, second, today}, answers, Weeks, 3, now)

	require.Len(t, got, 3)
	assert.Equal(t, Point{From: date(2026, 11, 30)}, got[0], "a week without practice, after one left out")
	assert.Equal(t, Point{From: date(2026, 12, 7), Answers: 80, Right: 70, Response: 500 * time.Millisecond,
		Speed: timing.Speed{WPM: 20, FWPM: 12}, Noise: 0.5, Level: 4}, got[1], "the speed and noise of 50 answers over 30")
	assert.Equal(t, Point{From: date(2026, 12, 14), Answers: 50, Right: 40, Level: 2}, got[2])
}

func TestMostTakesTheLatestAmongEquals(t *testing.T) {
	quiet, noisy := sitting(listen, time.Time{}), sitting(listen, time.Time{})
	noisy.Noise = 0.5
	noise := func(s store.SittingTotal) float64 { return s.Noise }

	assert.InDelta(t, 0.5, most([]store.SittingTotal{quiet, noisy}, noise), 0)
	assert.Zero(t, most([]store.SittingTotal{noisy, quiet}, noise))
	assert.InDelta(t, 0.5, most([]store.SittingTotal{noisy, quiet, noisy}, noise), 0)
	assert.Zero(t, most(nil, noise))
}

func TestSessionsPerLevel(t *testing.T) {
	levels := func(sittings ...[3]int) []store.SittingTotal {
		var out []store.SittingTotal
		for _, p := range sittings {
			out = append(out, store.SittingTotal{Level: p[0], Last: p[1], Next: p[2]})
		}
		return out
	}
	sittings := levels([3]int{2, 2, 2}, [3]int{2, 3, 3}, [3]int{3, 4, 5}, [3]int{5, 5, 5}, [3]int{5, 5, 5}, [3]int{5, 5, 6}, [3]int{6, 6, 6})

	assert.Equal(t, []int{2, 2, 1, 3}, SessionsPerLevel(sittings, 5), "two sittings share level 3, and level 6 is unfinished")
	assert.Equal(t, []int{1, 3}, SessionsPerLevel(sittings, 2))
	assert.Empty(t, SessionsPerLevel(levels([3]int{2, 2, 2}), 5))
	assert.Empty(t, SessionsPerLevel(levels([3]int{0, 0, 0}), 5), "a course without levels")
	assert.Empty(t, SessionsPerLevel(nil, 5))
	assert.Equal(t, []int{1, 1}, SessionsPerLevel(levels([3]int{2, 2, 3}, [3]int{7, 7, 8}), 5), "levels an order change skipped")
}
