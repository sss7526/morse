package store

import (
	"database/sql"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

func everyCourse() *Progress {
	p := NewProgress()
	for _, c := range []drill.Course{listen, listenGroups, read, send} {
		recordOf(p, c)
	}
	return p
}

func TestProfileStartsOnce(t *testing.T) {
	p := everyCourse()
	require.Nil(t, p.Keying)

	profile := p.Profile()

	require.NotNil(t, profile)
	assert.Empty(t, profile)
	profile[keyer.Straight] = &keyer.Hand{}
	assert.Equal(t, profile, p.Keying)
	assert.Equal(t, profile, p.Profile())
}

func TestStandingAddsNoRecord(t *testing.T) {
	p := NewProgress()

	assert.Equal(t, koch.NewStanding(koch.Order), p.Standing(listen))
	assert.Equal(t, koch.Standing{Order: "KMURESNAPTLWIFOYJVGHBCDXZQ", Level: 8}, p.Standing(listenWords))
	assert.Empty(t, p.Courses)

	recordOf(p, listenWords).Standing.Level = 9
	assert.Equal(t, 9, p.Standing(listenWords).Level)
}

func TestStartedNeedsAnAnswer(t *testing.T) {
	p := NewProgress()
	assert.False(t, p.Started(listen), "a new course")

	s, _, err := p.Start(listen, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))
	require.NoError(t, err)
	assert.False(t, p.Started(listen), "a session with no answer")

	prompt, ok := s.Next()
	for ok && prompt.Intro {
		prompt, ok = s.Next()
	}
	require.True(t, ok)
	_, answered := s.Answer(prompt.Word()[0].Text, testutil.T0)
	require.True(t, answered)
	assert.True(t, p.Started(listen))
	assert.False(t, p.Started(listenWords), "another course")

	recordOf(p, listen).Standing.Level++
	recordOf(p, listen).Standing.Recent = nil
	assert.True(t, p.Started(listen), "a new level with no answer")

	p.Clear(listen)
	assert.False(t, p.Started(listen), "a course reset")
}

func TestClearASkillClearsEveryCourseInIt(t *testing.T) {
	p := everyCourse()

	p.Clear(drill.Course{Skill: drill.Listen})

	assert.ElementsMatch(t, []drill.Course{read, send}, slices.Collect(maps.Keys(p.Courses)))
}

func TestClearACourseClearsItAlone(t *testing.T) {
	p := everyCourse()

	p.Clear(listenGroups)
	assert.ElementsMatch(t, []drill.Course{listen, read, send}, slices.Collect(maps.Keys(p.Courses)))

	p.Clear(listen)
	assert.ElementsMatch(t, []drill.Course{read, send}, slices.Collect(maps.Keys(p.Courses)))
}

func TestClearKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for c, kept := range map[drill.Course]bool{
		{Skill: drill.Send}:   false,
		send:                  true,
		{Skill: drill.Listen}: true,
		listenGroups:          true,
	} {
		p := everyCourse()
		hand := &keyer.Hand{Dit: 98 * time.Millisecond}
		p.Profile()[keyer.Straight] = hand

		p.Clear(c)

		if kept {
			assert.Same(t, hand, p.Keying[keyer.Straight], c.Name())
		} else {
			assert.Nil(t, p.Keying, c.Name())
		}
	}
}

func TestClearAll(t *testing.T) {
	p := everyCourse()
	p.Profile()[keyer.Straight] = &keyer.Hand{Dit: 98 * time.Millisecond}

	p.ClearAll()

	assert.Empty(t, p.Courses)
	assert.NotNil(t, p.Courses, "cleared progress still takes new records")
	assert.Nil(t, p.Keying)
}

func TestSaveThenLoad(t *testing.T) {
	db := newDB(t)
	p := NewProgress()
	for _, skill := range drill.Skills {
		for _, m := range drill.Offers(skill) {
			c := drill.Course{Skill: skill, Material: m}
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
	unlocked, mixed := 0, 0
	for key, want := range p.Courses {
		unlocked += want.Standing.Level - NewProgress().Standing(key).Level
		mixed += len(want.Mixed)
		assert.Equal(t, want.Standing.Level, got.Courses[key].Standing.Level, key.Name())
		assert.Equal(t, want.Standing.Recent, got.Courses[key].Standing.Recent, key.Name())
		assert.Equal(t, want.Stats, got.Courses[key].Stats, key.Name())
		assert.Equal(t, want.Streaks, got.Courses[key].Streaks, key.Name())
		assert.Equal(t, want.Mixed, got.Courses[key].Mixed, key.Name())
	}
	assert.Positive(t, unlocked, "the sessions cross an unlock")
	assert.Positive(t, mixed, "the sessions mix characters up")
	assert.Equal(t, p.Keying, got.Keying)
	assert.Equal(t, 2*len(p.Courses), count(t, db, "sitting"))
}

func TestLoadFitsLevels(t *testing.T) {
	db := newDB(t)
	exec(t, db, `INSERT INTO course (skill, material, level) VALUES
		('listen', 'words', 3), ('listen', 'characters', 99), ('send', 'mycalls', 7)`)

	p, err := db.Load()

	require.NoError(t, err)
	assert.Equal(t, 8, p.Standing(listenWords).Level, "the level words start at")
	assert.Equal(t, 41, p.Standing(listen).Level, "the last level")
	assert.Zero(t, p.Standing(drill.Course{Skill: drill.Send, Material: drill.MyCalls}).Level)
}

func TestLoadRefusesUnknownCourses(t *testing.T) {
	for row, want := range map[string]string{
		"'copy', 'characters'": "copy",
		"'listen', 'poetry'":   "poetry",
		"'read', 'groups'":     "drill: read has no groups course; want characters",
	} {
		db := newDB(t)
		exec(t, db, "INSERT INTO course (skill, material, level) VALUES ("+row+", 2)")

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
		require.NoError(t, db.Save(sitting, right, nil, testutil.T0))
	}
	right.Next = 3
	require.NoError(t, db.Save(sitting, right, nil, testutil.T0))

	p, err := db.Load()

	require.NoError(t, err)
	assert.Equal(t, 3, p.Standing(listen).Level)
	assert.Empty(t, p.Standing(listen).Recent, "the answers at level 2 stay out of level 3's window")
	assert.Equal(t, koch.Window, count(t, db, "answer"))
}

func TestLoadReadsTheMixUpsOfTheLevel(t *testing.T) {
	db := newDB(t)
	sitting := &Sitting{Course: listenProsigns, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	for _, a := range []drill.Answered{
		{Level: 3, Next: 4, Answers: []bool{false}, Results: []drill.Sent{{Char: code.SK, Mistaken: code.AR}}},
		{Level: 4, Next: 4, Answers: []bool{true}, Results: []drill.Sent{{Char: code.AR, Correct: true}}},
		{Level: 4, Next: 4, Answers: []bool{false}, Results: []drill.Sent{{Char: code.BT, Mistaken: code.SK}}},
		{Level: 4, Next: 4, Answers: []bool{false}, Results: []drill.Sent{{Char: code.BT, Mistaken: code.Unreadable}}},
		{Level: 4, Next: 4, Answers: []bool{false}, Results: []drill.Sent{{Char: code.BT, Mistaken: 'E'}}},
	} {
		require.NoError(t, db.Save(sitting, a, nil, testutil.T0))
	}

	p, err := db.Load()

	require.NoError(t, err)
	r := p.Courses[listenProsigns]
	require.Equal(t, code.BT, r.Standing.Newest())
	assert.Equal(t, map[rune]int{code.AR: 1, code.BT: 0}, r.Streaks)
	assert.Equal(t, map[rune]bool{code.SK: true}, r.Mixed)
}

func TestSaveRecordsTheSitting(t *testing.T) {
	db := newDB(t)
	a := drill.Answered{Level: 2, Next: 2, Sent: "<AR>", Text: "#", Answers: []bool{false}, Results: []drill.Sent{{Char: 0xE000}}}
	require.NoError(t, db.Save(&Sitting{Course: listenProsigns, Started: testutil.T0, Speed: timing.Speed{WPM: 25, FWPM: 12}, Noise: 0.5}, a, nil, testutil.T0))
	require.NoError(t, db.Save(&Sitting{Course: send, Started: testutil.T0, Speed: timing.Speed{WPM: 20}, Keyer: keyer.IambicB}, a, nil, testutil.T0))

	type row struct {
		started          string
		wpm, fwpm, noise float64
		keyer            sql.NullString
	}
	var rows []row
	require.NoError(t, db.each("SELECT started, wpm, fwpm, noise, keyer FROM sitting ORDER BY id", nil, func(rs *sql.Rows) error {
		var r row
		err := rs.Scan(&r.started, &r.wpm, &r.fwpm, &r.noise, &r.keyer)
		rows = append(rows, r)
		return err
	}))
	started := testutil.T0.UTC().Format(time.RFC3339)
	assert.Equal(t, []row{
		{started, 25, 12, 0.5, sql.NullString{}},
		{started, 20, 20, 0, sql.NullString{String: "iambic-b", Valid: true}},
	}, rows, "with no Farnsworth speed, both speeds are the same")

	var character string
	var ms sql.NullInt64
	require.NoError(t, db.each("SELECT character, response_ms FROM result LIMIT 1", nil, func(rs *sql.Rows) error {
		return rs.Scan(&character, &ms)
	}))
	assert.Equal(t, "AR", character)
	assert.False(t, ms.Valid, "a wrong answer has no time")
}

func TestSaveRecordsTheMistakenCharacter(t *testing.T) {
	db := newDB(t)
	a := drill.Answered{Level: 2, Next: 2, Sent: "KMURE", Text: "K<AR>#E", Answers: []bool{true, false, false, false, true}, Results: []drill.Sent{
		{Char: 'K', Correct: true},
		{Char: 'M', Mistaken: code.AR},
		{Char: 'U', Mistaken: code.Unreadable},
		{Char: 'R'},
		{Char: 'E', Correct: true},
	}}
	require.NoError(t, db.Save(&Sitting{Course: listenGroups, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}, a, nil, testutil.T0))

	var got []sql.NullString
	require.NoError(t, db.each("SELECT mistaken FROM result ORDER BY id", nil, func(rs *sql.Rows) error {
		var m sql.NullString
		err := rs.Scan(&m)
		got = append(got, m)
		return err
	}))
	assert.Equal(t, []sql.NullString{{}, {String: "AR", Valid: true}, {String: "#", Valid: true}, {}, {}}, got)
}

func TestAMissSavesNoAnswer(t *testing.T) {
	db := newDB(t)
	s := &Sitting{Course: listen, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	miss := drill.Answered{Level: 2, Next: 2, Sent: "K", Answers: []bool{false}, Results: []drill.Sent{{Char: 'K'}}}
	require.NoError(t, db.Save(s, miss, nil, testutil.T0))

	answers, err := db.CharAnswers(listen)
	require.NoError(t, err)
	assert.Equal(t, []CharAnswer{{Started: answers[0].Started, Char: "K"}}, answers)
	p, err := db.Load()
	require.NoError(t, err)
	assert.Equal(t, []bool{false}, recordOf(p, listen).Standing.Recent)
	assert.Equal(t, []drill.CharResult{{}}, recordOf(p, listen).Stats['K'].Results)
}

func TestSaveRecordsWhenThePromptWasAnswered(t *testing.T) {
	db := newDB(t)
	s := &Sitting{Course: listen, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	a := drill.Answered{Level: 2, Next: 2, Sent: "K", Text: "K", Answers: []bool{true}}
	for _, at := range []time.Duration{2500 * time.Millisecond, time.Hour, -time.Hour} {
		require.NoError(t, db.Save(s, a, nil, testutil.T0.Add(at)))
	}

	var got []int
	require.NoError(t, db.each("SELECT elapsed_ms FROM item ORDER BY id", nil, func(rs *sql.Rows) error {
		var ms int
		err := rs.Scan(&ms)
		got = append(got, ms)
		return err
	}))
	assert.Equal(t, []int{2500, 3600000, 0}, got, "a time before the start counts as the start")
}

func TestSaveIsOneStep(t *testing.T) {
	db := newDB(t)
	exec(t, db, "CREATE TRIGGER refuse BEFORE INSERT ON rhythm BEGIN SELECT RAISE(ABORT, 'refused'); END")
	sitting := &Sitting{Course: send, Started: testutil.T0, Speed: timing.Speed{WPM: 20}, Keyer: keyer.Straight}
	a := drill.Answered{Level: 2, Next: 2, Sent: "K", Text: "K", Answers: []bool{true}, Results: []drill.Sent{{Char: 'K'}}}
	p := keyer.Profile{keyer.Straight: {Rhythm: keyer.Rhythm{keyer.InsideDit: {Dits: 1, Spread: 0.3}}}}

	err := db.Save(sitting, a, p, testutil.T0)

	require.ErrorContains(t, err, "refused")
	assert.Contains(t, err.Error(), "store: "+db.path+": ")
	for _, table := range []string{"course", "sitting", "item", "answer", "result", "keyer", "rhythm"} {
		assert.Zero(t, count(t, db, table), table)
	}

	exec(t, db, "DROP TRIGGER refuse")
	require.NoError(t, db.Save(sitting, a, p, testutil.T0), "the sitting has no row yet, and gets one")
	assert.Equal(t, 1, count(t, db, "sitting"))
}

func TestClear(t *testing.T) {
	for c, left := range map[drill.Course][]drill.Course{
		listen:              {listenGroups, send},
		{Skill: drill.Send}: {listen, listenGroups},
		send:                {listen, listenGroups},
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
		assert.Equal(t, len(left), count(t, db, "sitting"), "a course takes its answers with it")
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
	for _, table := range []string{"sitting", "item", "answer", "result", "rhythm"} {
		assert.Zero(t, count(t, db, table), table)
	}
	assert.Equal(t, 1, count(t, db, "setting"))
}
