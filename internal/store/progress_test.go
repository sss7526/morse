package store

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

func everyCourse() *Progress {
	f := NewProgress()
	for _, c := range []drill.Course{listen, listenGroups, read, send} {
		recordOf(f, c)
	}
	return f
}

func TestProfileStartsOnce(t *testing.T) {
	f := everyCourse()
	require.Nil(t, f.Keying)

	p := f.Profile()

	require.NotNil(t, p)
	assert.Empty(t, p)
	p[keyer.Straight] = &keyer.Hand{}
	assert.Equal(t, p, f.Keying)
	assert.Equal(t, p, f.Profile())
}

func TestStandingAddsNoRecord(t *testing.T) {
	f := NewProgress()

	assert.Equal(t, koch.NewStanding(koch.Order), f.Standing(listen))
	assert.Equal(t, koch.Standing{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, f.Standing(listenWords))
	assert.Empty(t, f.Courses)

	recordOf(f, listenWords).Standing.Level = 9
	assert.Equal(t, 9, f.Standing(listenWords).Level)
}

func TestStartedNeedsAnAnswer(t *testing.T) {
	f := NewProgress()
	assert.False(t, f.Started(listen), "a new course")

	s, err := f.Start(listen, DefaultSettings(), testutil.Rand(1, 2))
	require.NoError(t, err)
	assert.False(t, f.Started(listen), "a session with no answer")

	p, ok := s.Next()
	for ok && p.Intro {
		p, ok = s.Next()
	}
	require.True(t, ok)
	_, answered := s.Answer(p.Word[0].Text, testutil.T0)
	require.True(t, answered)
	assert.True(t, f.Started(listen))
	assert.False(t, f.Started(listenWords), "another course")

	recordOf(f, listen).Standing.Level++
	recordOf(f, listen).Standing.Recent = nil
	assert.True(t, f.Started(listen), "a new level with no answer")

	f.Clear(listen)
	assert.False(t, f.Started(listen), "a course reset")
}

func TestClearAModeClearsEveryCourseInIt(t *testing.T) {
	f := everyCourse()

	f.Clear(drill.Course{Kind: drill.Listen})

	assert.ElementsMatch(t, []drill.Course{read, send}, slices.Collect(maps.Keys(f.Courses)))
}

func TestClearACourseClearsItAlone(t *testing.T) {
	f := everyCourse()

	f.Clear(listenGroups)
	assert.ElementsMatch(t, []drill.Course{listen, read, send}, slices.Collect(maps.Keys(f.Courses)))

	f.Clear(listen)
	assert.ElementsMatch(t, []drill.Course{read, send}, slices.Collect(maps.Keys(f.Courses)))
}

func TestClearKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for c, kept := range map[drill.Course]bool{
		{Kind: drill.Send}:   false,
		send:                 true,
		{Kind: drill.Listen}: true,
		listenGroups:         true,
	} {
		f := everyCourse()
		hand := &keyer.Hand{Dit: 98 * time.Millisecond}
		f.Profile()[keyer.Straight] = hand

		f.Clear(c)

		if kept {
			assert.Same(t, hand, f.Keying[keyer.Straight], c.Name())
		} else {
			assert.Nil(t, f.Keying, c.Name())
		}
	}
}

func TestClearAll(t *testing.T) {
	f := everyCourse()
	f.Profile()[keyer.Straight] = &keyer.Hand{Dit: 98 * time.Millisecond}

	f.ClearAll()

	assert.Empty(t, f.Courses)
	assert.NotNil(t, f.Courses, "a cleared file still takes new records")
	assert.Nil(t, f.Keying)
}
