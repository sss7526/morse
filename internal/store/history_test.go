package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

// answerAt saves one answer of s, at level, for each of times after its start.
func answerAt(t *testing.T, db *DB, s *Sitting, level int, correct bool, times ...time.Duration) {
	t.Helper()
	a := drill.Answered{Level: level, Next: level, Sent: "K", Text: "K", Answers: []bool{correct}}
	for _, at := range times {
		require.NoError(t, db.Save(s, a, nil, s.Started.Add(at)))
	}
}

func TestSittingsTotalsEachSitting(t *testing.T) {
	db := newDB(t)
	first := &Sitting{Course: listen, Started: testutil.T0, Speed: timing.Speed{WPM: 25, FWPM: 12}, Noise: 0.5}
	answerAt(t, db, first, 2, true, 3*time.Second, 5*time.Second)
	answerAt(t, db, first, 3, false, 9*time.Second)
	other := &Sitting{Course: send, Started: testutil.T0.Add(time.Hour), Speed: timing.Speed{WPM: 20}, Keyer: keyer.Tap}
	answerAt(t, db, other, 5, true, time.Second)
	second := &Sitting{Course: listen, Started: testutil.T0.Add(2 * time.Hour), Speed: timing.Speed{WPM: 20}}
	answerAt(t, db, second, 4, true, time.Second)
	unlock := drill.Answered{Level: 4, Next: 5, Sent: "K", Text: "K", Answers: []bool{true}}
	require.NoError(t, db.Save(second, unlock, nil, second.Started.Add(2*time.Second)))

	got, err := db.Sittings()

	require.NoError(t, err)
	assert.Equal(t, []SittingTotal{
		{Sitting: *first, Answers: 3, Right: 2, Level: 2, Last: 3, Next: 4, Practiced: 9 * time.Second},
		{Sitting: *other, Answers: 1, Right: 1, Level: 5, Last: 5, Next: 5, Practiced: time.Second},
		{Sitting: *second, Answers: 2, Right: 2, Level: 4, Last: 4, Next: 5, Practiced: 2 * time.Second},
	}, got)
}

func TestSittingsCountEachWordOfAnItemAndItsTimeOnce(t *testing.T) {
	db := newDB(t)
	s := &Sitting{Course: listenGroups, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	a := drill.Answered{Level: 2, Next: 2, Sent: "KMKMK", Text: "KMKMM", Answers: []bool{true, true, true, true, false}}
	require.NoError(t, db.Save(s, a, nil, testutil.T0.Add(8*time.Second)))

	got, err := db.Sittings()

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 5, got[0].Answers)
	assert.Equal(t, 4, got[0].Right)
	assert.Equal(t, 8*time.Second, got[0].Practiced)
}

func TestSittingsLeaveOutIdleTime(t *testing.T) {
	for name, tc := range map[string]struct {
		times []time.Duration
		want  time.Duration
	}{
		"a pause":            {[]time.Duration{2 * time.Second, time.Hour, time.Hour + 3*time.Second}, 5*time.Second + idleAfter},
		"a slow first":       {[]time.Duration{time.Hour}, idleAfter},
		"a clock set back":   {[]time.Duration{30 * time.Second, 10 * time.Second, 15 * time.Second}, 35 * time.Second},
		"before the sitting": {[]time.Duration{-time.Hour, 4 * time.Second}, 4 * time.Second},
	} {
		db := newDB(t)
		answerAt(t, db, &Sitting{Course: listen, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}, 2, true, tc.times...)

		got, err := db.Sittings()

		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, tc.want, got[0].Practiced, name)
	}
}

func TestCharAnswersReadsOneCourse(t *testing.T) {
	db := newDB(t)
	a := drill.Answered{Level: 2, Next: 2, Sent: "<AR>MK", Text: "<AR>#", Answers: []bool{true, false, false}, Results: []drill.Sent{
		{Char: code.AR, Correct: true, Response: 420 * time.Millisecond},
		{Char: 'M', Mistaken: code.Unreadable},
		{Char: 'K'},
	}}
	later := testutil.T0.Add(time.Hour)
	for c, at := range map[drill.Course]time.Time{listenProsigns: testutil.T0, listen: later} {
		require.NoError(t, db.Save(&Sitting{Course: c, Started: at, Speed: timing.Speed{WPM: 20}}, a, nil, at))
	}

	got, err := db.CharAnswers(listenProsigns)

	require.NoError(t, err)
	assert.Equal(t, []CharAnswer{
		{Started: testutil.T0, Char: "AR", Correct: true, Response: 420 * time.Millisecond},
		{Started: testutil.T0, Char: "M", Mistaken: "#"},
		{Started: testutil.T0, Char: "K"},
	}, got)
}

func TestHistoryGoesWithItsCourse(t *testing.T) {
	db := newDB(t)
	for _, c := range []drill.Course{listen, send} {
		play(t, db, NewProgress(), c, 10)
	}

	require.NoError(t, db.Clear(listen))

	sittings, err := db.Sittings()
	require.NoError(t, err)
	require.Len(t, sittings, 1)
	assert.Equal(t, send, sittings[0].Course)
	answers, err := db.CharAnswers(listen)
	require.NoError(t, err)
	assert.Empty(t, answers)
}

func TestHistoryOfANewDatabaseIsEmpty(t *testing.T) {
	db := newDB(t)

	sittings, err := db.Sittings()
	require.NoError(t, err)
	assert.Empty(t, sittings)
	answers, err := db.CharAnswers(listen)
	require.NoError(t, err)
	assert.Empty(t, answers)
}
