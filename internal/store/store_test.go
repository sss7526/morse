package store

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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

// requirePrivate checks that the user alone can read the file at path, where
// the platform has modes.
func requirePrivate(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		require.Equal(t, os.FileMode(0o600), info.Mode().Perm(), path)
	}
}

// play answers a session of n prompts of course c, four in five of them
// right, saving each.
func play(t *testing.T, db *DB, p *Progress, c drill.Course, n int) {
	t.Helper()
	settings := DefaultSettings()
	settings.Session, settings.Callsign = n, "W1XYZ"
	s, err := p.Start(c, settings, testutil.Rand(1, 2))
	require.NoError(t, err)
	sitting := &Sitting{Course: c, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	profile := keyer.Profile{}
	if c.Kind == drill.Send {
		sitting.Keyer, profile = keyer.Straight, p.Profile()
	}
	for i := 0; ; i++ {
		prompt, ok := s.Next()
		if !ok {
			return
		}
		if prompt.Intro {
			continue
		}
		patterns := prompt.Word.Patterns()
		if i%5 == 0 {
			patterns[0] = "......-"
		}
		if c.Material.Sequence() {
			_, ok = s.AnswerKeyed(patterns)
		} else {
			s.Expect(testutil.T0)
			_, ok = s.AnswerPattern(patterns[0], testutil.T0.Add(time.Duration(i-3)*123456*time.Microsecond))
		}
		require.True(t, ok)
		if sitting.Keyer != "" {
			profile[keyer.Straight] = &keyer.Hand{
				Dit:    60*time.Millisecond + time.Duration(i)*time.Microsecond/3,
				Rhythm: keyer.Rhythm{keyer.DahLength: {Dits: 3.1, Spread: 0.3 / float64(i+1)}},
			}
		}
		require.NoError(t, db.Save(sitting, s.Answered(), profile))
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config, err := os.UserConfigDir()
	require.NoError(t, err)

	path, err := DefaultPath()

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(config, "morse", "morse.db"), path)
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

func TestUpdateCheckKeepsTheLastAnswer(t *testing.T) {
	db := newDB(t)
	checked, latest, err := db.UpdateCheck()
	require.NoError(t, err)
	assert.Zero(t, checked)
	assert.Empty(t, latest)

	require.NoError(t, db.SaveUpdateCheck(testutil.T0.Add(-time.Hour), "v0.4.0"))
	require.NoError(t, db.SaveUpdateCheck(testutil.T0, "v0.5.0"))
	checked, latest, err = db.UpdateCheck()

	require.NoError(t, err)
	assert.True(t, testutil.T0.Equal(checked))
	assert.Equal(t, "v0.5.0", latest)
	assert.Equal(t, 1, count(t, db, "update_check"))
}

func TestBackup(t *testing.T) {
	db := newDB(t)
	p := NewProgress()
	play(t, db, p, send, 10)
	path := db.path + ".bak"
	require.NoError(t, os.WriteFile(path, []byte("older"), 0o600))

	require.NoError(t, db.Backup(path))

	requirePrivate(t, path)
	entries, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".*"))
	require.NoError(t, err)
	assert.Empty(t, entries, "no temporary file stays")
	got, err := openDB(t, path).Load()
	require.NoError(t, err)
	assert.Equal(t, p.Courses[send].Stats, got.Courses[send].Stats)
	assert.Equal(t, p.Keying, got.Keying)
}

func TestBackupDropsTheLogOfTheOlderOne(t *testing.T) {
	db := newDB(t)
	play(t, db, NewProgress(), listen, 10)
	path := db.path + ".bak"
	require.NoError(t, os.WriteFile(path+"-wal", []byte("older"), 0o600))

	require.NoError(t, db.Backup(path))

	assert.NoFileExists(t, path+"-wal", "SQLite would apply it to the new copy")
}

func TestSetAsideTakesTheLogAlong(t *testing.T) {
	dir := t.TempDir()
	path, backup := filepath.Join(dir, "morse.db"), filepath.Join(dir, "morse.db.bak")
	for _, name := range []string{path, path + "-wal", backup, backup + "-shm"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0o600))
	}

	require.NoError(t, SetAside(path, backup))

	assert.NoFileExists(t, path)
	assert.NoFileExists(t, path+"-wal")
	assert.NoFileExists(t, backup+"-shm")
	for name, want := range map[string]string{backup: path, backup + "-wal": path + "-wal"} {
		data, err := os.ReadFile(name) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)
		assert.Equal(t, want, string(data))
	}
	require.Error(t, SetAside(path, backup), "no file")
}

func TestSetAsideThatFailsKeepsTheLog(t *testing.T) {
	dir := t.TempDir()
	path, backup := filepath.Join(dir, "morse.db"), filepath.Join(dir, "morse.db.bak")
	for _, name := range []string{path, path + "-wal"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0o600))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(backup, "folder"), 0o700))

	require.Error(t, SetAside(path, backup))

	assert.FileExists(t, path)
	assert.FileExists(t, path+"-wal")
}

func TestSaveWaitsForAnotherProgram(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	db, other := openDB(t, path), openDB(t, path)
	tx, err := other.db.Begin()
	require.NoError(t, err)
	_, err = tx.Exec("DELETE FROM contact")
	require.NoError(t, err)
	released := make(chan error, 1)
	time.AfterFunc(100*time.Millisecond, func() { released <- tx.Commit() })

	require.NoError(t, db.SaveSettings(DefaultSettings()))

	require.NoError(t, <-released)
}

func TestCheckFindsDamage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	db := openDB(t, path)
	play(t, db, NewProgress(), listen, 200)
	require.NoError(t, db.Check())
	require.NoError(t, db.Close())
	data, err := os.ReadFile(path) // #nosec G304 -- the test's own database.
	require.NoError(t, err)
	copy(data[len(data)/2:], make([]byte, 8192))
	require.NoError(t, os.WriteFile(path, data, 0o600)) // #nosec G703 -- the test's own directory.

	require.ErrorIs(t, openDB(t, path).Check(), ErrFormat)
}

func TestBackupThatFailsKeepsTheOlderOne(t *testing.T) {
	db := newDB(t)
	path := db.path + ".bak"
	require.NoError(t, os.WriteFile(path, []byte("older"), 0o600))
	require.NoError(t, db.Close())

	require.Error(t, db.Backup(path))

	data, err := os.ReadFile(path) // #nosec G304 -- a file this test wrote.
	require.NoError(t, err)
	assert.Equal(t, "older", string(data))
}

func TestOpenRefuses(t *testing.T) {
	foreign := func(statement string) func(*testing.T, string) {
		return func(t *testing.T, path string) {
			db, err := sql.Open("sqlite", path)
			require.NoError(t, err)
			_, err = db.ExecContext(context.Background(), statement)
			require.NoError(t, errors.Join(err, db.Close()))
		}
	}
	text := func(content string) func(*testing.T, string) {
		return func(t *testing.T, path string) { require.NoError(t, os.WriteFile(path, []byte(content), 0o600)) }
	}
	for name, write := range map[string]func(*testing.T, string){
		"a word":                     text("notes"),
		"a text file":                text(string(make([]byte, 5000)) + "notes"),
		"another program's database": foreign("CREATE TABLE note (body TEXT)"),
		"another application's id":   foreign("PRAGMA application_id = 5; CREATE TABLE note (body TEXT)"),
		"format 9":                   foreign("PRAGMA application_id = 1836020339; PRAGMA user_version = 9"),
	} {
		path := filepath.Join(t.TempDir(), "morse.db")
		write(t, path)
		before, err := os.ReadFile(path) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)

		_, err = Open(path)

		require.ErrorIs(t, err, ErrFormat, name)
		require.ErrorContains(t, err, path, name)
		after, err := os.ReadFile(path) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)
		assert.Equal(t, before, after, "%s stays as it was", name)
	}
}

func TestOpenReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	_, err := OpenReadOnly(path)
	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.NoFileExists(t, path)
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	_, err = OpenReadOnly(path)
	require.ErrorIs(t, err, fs.ErrNotExist, "a file a trainer has yet to fill")

	db := openDB(t, path)
	s := DefaultSettings()
	s.WPM = 25
	require.NoError(t, db.SaveSettings(s))
	reader, err := OpenReadOnly(path)
	require.NoError(t, err, "beside the open database")
	got, err := reader.Settings()
	require.NoError(t, err)
	assert.Equal(t, s, got)
	require.Error(t, reader.SaveSettings(s))
	require.NoError(t, reader.Close())
	require.NoError(t, db.Close())

	reader, err = OpenReadOnly(path)
	require.NoError(t, err, "with the database closed")
	_, err = reader.Settings()
	require.NoError(t, err)
	require.NoError(t, reader.Close())
}

func TestOpenReadOnlyRefusesAnotherFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))

	_, err := OpenReadOnly(path)

	require.ErrorIs(t, err, ErrFormat)
}

func TestOpenReportsAFileItCannotOpen(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	for name, path := range map[string]string{
		"a directory":        dir,
		"under a plain file": filepath.Join(file, "morse.db"),
	} {
		_, err := Open(path)

		_, isPath := errors.AsType[*os.PathError](err)
		assert.True(t, isPath, name)
		assert.NotErrorIs(t, err, ErrFormat, name)
	}
}

func TestOpenTakesAnyPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a b?c#d%20é", "my morse.db")
	play(t, openDB(t, path), NewProgress(), listen, 3)
	assert.FileExists(t, path)
}

func TestOpenKeepsTheFilePrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse", "morse.db")
	play(t, openDB(t, path), NewProgress(), listen, 3)

	requirePrivate(t, path)
	requirePrivate(t, path+"-wal")
	info, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
	}
}

func TestOpenAfterACrashKeepsTheAnswers(t *testing.T) {
	// A copy of the file and its log, taken while the database is open, is
	// what a killed trainer leaves.
	db := newDB(t)
	p := NewProgress()
	play(t, db, p, listen, 20)
	path := filepath.Join(t.TempDir(), "morse.db")
	for _, suffix := range []string{"", "-wal"} {
		data, err := os.ReadFile(db.path + suffix) // #nosec G304 -- the test's own database.
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path+suffix, data, 0o600)) // #nosec G703 -- the test's own directory.
	}

	got, err := openDB(t, path).Load()

	require.NoError(t, err)
	assert.Equal(t, p.Courses[listen].Stats, got.Courses[listen].Stats)
}
