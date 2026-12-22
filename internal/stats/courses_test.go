package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
)

func TestCourses(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 30, 0, 0, berlin(t))
	sittings := []store.SittingTotal{sitting(send, now.AddDate(0, 0, -9))}
	for i := range RecentSessions + 2 {
		s := sitting(listen, now.Add(-time.Hour)) // The day before, there.
		s.Right = 25 + i
		sittings = append(sittings, s)
	}

	got := Courses(sittings, now)

	require.Len(t, got, 2)
	assert.Equal(t, listen, got[0].Course, "menu order")
	assert.Equal(t, 1, got[0].DaysAgo)
	assert.Equal(t, time.Duration(RecentSessions+2)*5*time.Minute, got[0].Practiced)
	require.Len(t, got[0].Scores, RecentSessions)
	assert.InDelta(t, 0.54, got[0].Scores[0], 1e-9, "the oldest two left out")
	assert.InDelta(t, 0.76, got[0].Scores[RecentSessions-1], 1e-9)
	assert.Equal(t, Course{Course: send, Practiced: 5 * time.Minute, DaysAgo: 9, Scores: []float64{0.8}}, got[1])
}

func TestCoursesAfterAClockSetBack(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	got := Courses([]store.SittingTotal{sitting(listen, now.AddDate(0, 0, 3))}, now)

	require.Len(t, got, 1)
	assert.Zero(t, got[0].DaysAgo)
}
