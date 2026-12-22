package stats

import (
	"time"

	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// Span is the length of time one point of a trend covers.
type Span int

const (
	Days Span = iota
	Weeks
	Months
)

// Point sums up a course over one span. Answers is 0 when it holds none, and
// then only From is set.
type Point struct {
	From           time.Time
	Answers, Right int
	// Response is the median time of the right answers, 0 when none is timed.
	Response time.Duration
	// Speed and Noise are those of the most answers.
	Speed timing.Speed
	Noise float64
	// Level is the course's level after the span's last sitting.
	Level int
}

// SpanFor returns the shortest span whose last n points reach back to the
// first of sittings, or Months.
func SpanFor(sittings []store.SittingTotal, n int, now time.Time) Span {
	if len(sittings) == 0 {
		return Days
	}
	first, today := dateOf(sittings[0].Started, now.Location()), dateOf(now, now.Location())
	for _, span := range []Span{Days, Weeks} {
		if !first.Before(span.back(span.start(today), n-1)) {
			return span
		}
	}
	return Months
}

// start returns the first date of the span that holds date.
func (s Span) start(date time.Time) time.Time {
	switch s {
	case Weeks:
		return monday(date)
	case Months:
		return date.AddDate(0, 0, 1-date.Day())
	}
	return date
}

// back returns the start of the span n before the one that starts at from.
func (s Span) back(from time.Time, n int) time.Time {
	switch s {
	case Weeks:
		return from.AddDate(0, 0, -7*n)
	case Months:
		return from.AddDate(0, -n, 0)
	}
	return from.AddDate(0, 0, -n)
}

// Trend returns the last n spans up to now, the newest last, from the
// sittings and the answers of one course, each the oldest first.
func Trend(sittings []store.SittingTotal, answers []store.CharAnswer, span Span, n int, now time.Time) []Point {
	points := make([]Point, n)
	index := map[time.Time]int{}
	last := span.start(dateOf(now, now.Location()))
	for i := range points {
		points[i].From = span.back(last, n-1-i)
		index[points[i].From] = i
	}
	at := func(started time.Time) (int, bool) {
		i, ok := index[span.start(dateOf(started, now.Location()))]
		return i, ok
	}

	held := make([][]store.SittingTotal, n)
	for _, s := range sittings {
		if i, ok := at(s.Started); ok {
			held[i] = append(held[i], s)
		}
	}
	responses := make([][]time.Duration, n)
	for _, a := range answers {
		if i, ok := at(a.Started); ok && a.Response > 0 {
			responses[i] = append(responses[i], a.Response)
		}
	}
	for i, own := range held {
		p := &points[i]
		for _, s := range own {
			p.Answers += s.Answers
			p.Right += s.Right
			p.Level = s.Next
		}
		p.Speed = most(own, func(s store.SittingTotal) timing.Speed { return s.Speed })
		p.Noise = most(own, func(s store.SittingTotal) float64 { return s.Noise })
		p.Response = median(responses[i])
	}
	return points
}

// SessionsPerLevel counts the sittings each of the last n finished levels of
// a course took, the newest last. A sitting counts for the level it began at
// and for each other it finished.
func SessionsPerLevel(sittings []store.SittingTotal, n int) []int {
	if len(sittings) == 0 {
		return nil
	}
	took := map[int]int{}
	for _, s := range sittings {
		for level := s.Level; level < max(s.Next, s.Level+1); level++ {
			took[level]++
		}
	}
	var out []int
	for level := sittings[0].Level; level < sittings[len(sittings)-1].Next; level++ {
		// A course whose order changed can skip a level.
		if took[level] > 0 {
			out = append(out, took[level])
		}
	}
	return out[max(0, len(out)-n):]
}

// most returns the value that the most answers of sittings had, the latest
// among equals.
func most[T comparable](sittings []store.SittingTotal, value func(store.SittingTotal) T) T {
	answers := map[T]int{}
	for _, s := range sittings {
		answers[value(s)] += s.Answers
	}
	var best T
	for _, s := range sittings {
		if v := value(s); answers[v] >= answers[best] {
			best = v
		}
	}
	return best
}
