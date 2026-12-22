package store

import (
	"database/sql"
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
	"github.com/sss7526/morse/internal/timing"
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

func TestSaveThenLoad(t *testing.T) {
	db := newDB(t)
	p := NewProgress()
	for _, k := range drill.Kinds {
		for _, m := range drill.Offers(k) {
			c := drill.Course{Kind: k, Material: m}
			play(t, db, p, c, 25)
			// A second session goes on from the first, close to an unlock.
			r := p.Courses[c]
			play(t, db, p, c, 60)
			require.NotEmpty(t, r.Stats, c.Name())
		}
	}

	got, err := db.Load()

	require.NoError(t, err)
	require.Len(t, got.Courses, len(p.Courses))
	for key, want := range p.Courses {
		assert.Equal(t, want.Standing.Level, got.Courses[key].Standing.Level, key.Name())
		assert.Equal(t, want.Standing.Recent, got.Courses[key].Standing.Recent, key.Name())
		assert.Equal(t, want.Stats, got.Courses[key].Stats, key.Name())
		require.NoError(t, got.Courses[key].Validate(), key.Name())
	}
	assert.Equal(t, p.Keying, got.Keying)
	assert.Equal(t, 2*len(p.Courses), count(t, db, "session"))
}

func TestLoadFitsLevels(t *testing.T) {
	db := newDB(t)
	exec(t, db, `INSERT INTO course (mode, material, level) VALUES
		('listen', 'words', 3), ('listen', 'characters', 99), ('send', 'mycalls', 7)`)

	p, err := db.Load()

	require.NoError(t, err)
	assert.Equal(t, 8, p.Standing(listenWords).Level, "the level words start at")
	assert.Equal(t, 41, p.Standing(listen).Level, "the last level")
	assert.Zero(t, p.Standing(drill.Course{Kind: drill.Send, Material: drill.MyCalls}).Level)
}

func TestLoadRefusesUnknownCourses(t *testing.T) {
	for row, want := range map[string]string{
		"'copy', 'characters'": "copy",
		"'listen', 'poetry'":   "poetry",
		"'read', 'groups'":     "drill: read has no groups course; want characters",
	} {
		db := newDB(t)
		exec(t, db, "INSERT INTO course (mode, material, level) VALUES ("+row+", 2)")

		_, err := db.Load()

		require.ErrorIs(t, err, ErrProgress, row)
		assert.ErrorContains(t, err, want, row)
	}
}

func TestLoadRefusesUnknownKeyers(t *testing.T) {
	db := newDB(t)
	exec(t, db, "INSERT INTO keyer (name) VALUES ('bug')")

	_, err := db.Load()

	require.ErrorIs(t, err, ErrProgress)
	require.ErrorContains(t, err, "bug")
}

func TestSaveKeepsTheLevelAfterAnUnlock(t *testing.T) {
	db := newDB(t)
	sitting := &Sitting{Course: listen, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	right := drill.Answered{Level: 2, Next: 2, Sent: "K", Text: "K", Answers: []bool{true}}
	for range koch.Window - 1 {
		require.NoError(t, db.Save(sitting, right, nil))
	}
	right.Next = 3
	require.NoError(t, db.Save(sitting, right, nil))

	p, err := db.Load()

	require.NoError(t, err)
	assert.Equal(t, 3, p.Standing(listen).Level)
	assert.Empty(t, p.Standing(listen).Recent, "the answers at level 2 stay out of level 3's window")
	assert.Equal(t, koch.Window, count(t, db, "answer"))
}

func TestSaveRecordsTheSession(t *testing.T) {
	db := newDB(t)
	a := drill.Answered{Level: 2, Next: 2, Sent: "<AR>", Text: "#", Answers: []bool{false}, Results: []drill.Sent{{Char: 0xE000}}}
	require.NoError(t, db.Save(&Sitting{Course: listenProsigns, Started: testutil.T0, Speed: timing.Speed{WPM: 25, FWPM: 12}}, a, nil))
	require.NoError(t, db.Save(&Sitting{Course: send, Started: testutil.T0, Speed: timing.Speed{WPM: 20}, Keyer: keyer.IambicB}, a, nil))

	type row struct {
		started   string
		wpm, fwpm float64
		keyer     sql.NullString
	}
	var rows []row
	require.NoError(t, db.each("SELECT started, wpm, fwpm, keyer FROM session ORDER BY id", nil, func(rs *sql.Rows) error {
		var r row
		err := rs.Scan(&r.started, &r.wpm, &r.fwpm, &r.keyer)
		rows = append(rows, r)
		return err
	}))
	started := testutil.T0.UTC().Format(time.RFC3339)
	assert.Equal(t, []row{
		{started, 25, 12, sql.NullString{}},
		{started, 20, 20, sql.NullString{String: "iambic-b", Valid: true}},
	}, rows, "with no Farnsworth speed, both speeds are the same")

	var character string
	var ms sql.NullInt64
	require.NoError(t, db.each("SELECT character, response_ms FROM result LIMIT 1", nil, func(rs *sql.Rows) error {
		return rs.Scan(&character, &ms)
	}))
	assert.Equal(t, "AR", character)
	assert.False(t, ms.Valid, "a wrong answer has no time")
}

func TestSaveIsOneStep(t *testing.T) {
	db := newDB(t)
	exec(t, db, "CREATE TRIGGER refuse BEFORE INSERT ON rhythm BEGIN SELECT RAISE(ABORT, 'refused'); END")
	sitting := &Sitting{Course: send, Started: testutil.T0, Speed: timing.Speed{WPM: 20}, Keyer: keyer.Straight}
	a := drill.Answered{Level: 2, Next: 2, Sent: "K", Text: "K", Answers: []bool{true}, Results: []drill.Sent{{Char: 'K'}}}
	p := keyer.Profile{keyer.Straight: {Rhythm: keyer.Rhythm{keyer.InsideDit: {Dits: 1, Spread: 0.3}}}}

	err := db.Save(sitting, a, p)

	require.ErrorContains(t, err, "refused")
	assert.Contains(t, err.Error(), "store: "+db.path+": ")
	for _, table := range []string{"course", "session", "item", "answer", "result", "keyer", "rhythm"} {
		assert.Zero(t, count(t, db, table), table)
	}

	exec(t, db, "DROP TRIGGER refuse")
	require.NoError(t, db.Save(sitting, a, p), "the sitting has no row yet, and gets one")
	assert.Equal(t, 1, count(t, db, "session"))
}

func TestClear(t *testing.T) {
	for c, left := range map[drill.Course][]drill.Course{
		listen:             {listenGroups, send},
		{Kind: drill.Send}: {listen, listenGroups},
		send:               {listen, listenGroups},
	} {
		db := newDB(t)
		p := NewProgress()
		for _, c := range []drill.Course{listen, listenGroups, send} {
			play(t, db, p, c, 10)
		}

		require.NoError(t, db.Clear(c))
		p.Clear(c)

		got, err := db.Load()
		require.NoError(t, err)
		assert.Len(t, got.Courses, len(left), c.Name())
		for _, key := range left {
			assert.Equal(t, p.Courses[key].Stats, got.Courses[key].Stats, "%s keeps %s", c.Name(), key.Name())
		}
		assert.Equal(t, p.Keying, got.Keying, c.Name())
		assert.Equal(t, len(left), count(t, db, "session"), "a course takes its answers with it")
		assert.Equal(t, count(t, db, "item"), count(t, db, "(SELECT DISTINCT item FROM answer)"))
		assert.Equal(t, count(t, db, "item"), count(t, db, "(SELECT DISTINCT item FROM result)"))
	}
}

func TestClearAllKeepsTheSettings(t *testing.T) {
	db := newDB(t)
	play(t, db, NewProgress(), send, 10)
	exec(t, db, "INSERT INTO setting VALUES ('wpm', 25)")

	require.NoError(t, db.ClearAll())

	p, err := db.Load()
	require.NoError(t, err)
	assert.Equal(t, NewProgress(), p)
	for _, table := range []string{"session", "item", "answer", "result", "rhythm"} {
		assert.Zero(t, count(t, db, table), table)
	}
	assert.Equal(t, 1, count(t, db, "setting"))
}
