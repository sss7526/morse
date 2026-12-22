// Package store keeps a learner's settings, progress and every answer in a
// SQLite database, starts drill sessions from that progress, and says when a
// course opens.
package store

import (
	"database/sql"
	_ "embed" // schema.sql
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/timing"
)

const (
	// applicationID marks a SQLite file as morse's: "mors" in ASCII.
	applicationID = 0x6d6f7273
	// format is the version of schema.sql.
	format = 1
)

//go:embed schema.sql
var schema string

// ErrFormat reports a file that holds no database this build can read: no
// database at all, a damaged one, another program's, or one of another
// format.
var ErrFormat = errors.New("not a morse database this version can read")

// ErrProgress reports a database whose progress this build cannot use, as one
// that holds a course it lacks.
var ErrProgress = errors.New("holds progress this version cannot use")

// Sitting is one run of a course, whose answers DB.Save records together.
type Sitting struct {
	Course  drill.Course
	Started time.Time
	Speed   timing.Speed
	// Keyer is empty outside the Send mode.
	Keyer keyer.Kind

	// id is the session's row, or 0 before the first save.
	id int64
}

// DB is a learner's database.
type DB struct {
	path string
	db   *sql.DB
}

// DefaultPath returns morse/morse.db under os.UserConfigDir.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return filepath.Join(dir, "morse", "morse.db"), nil
}

// Open opens the database at path, making it, readable by the user alone,
// when it is missing. It returns ErrFormat for a file it cannot read as one
// of morse's, and leaves the data in that file as it was.
func Open(path string) (*DB, error) {
	if err := makePrivate(path); err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	db, err := connect(path, "rw")
	if err != nil {
		return nil, err
	}
	if err := db.prepare(); err != nil {
		_ = db.db.Close()
		return nil, db.fail(err)
	}
	return db, nil
}

// OpenReadOnly opens the database at path to read it, beside a trainer that
// may have it open. It creates nothing: with no database at path it returns
// fs.ErrNotExist.
func OpenReadOnly(path string) (*DB, error) {
	if err := regular(path); err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	db, err := connect(path, "ro")
	if err != nil {
		return nil, err
	}
	empty, err := db.empty()
	if empty {
		// A trainer is about to write the tables.
		err = fs.ErrNotExist
	}
	if err != nil {
		_ = db.db.Close()
		return nil, db.fail(err)
	}
	return db, nil
}

// Load reads all progress. It fits each course to the order and levels its
// material has now. It returns ErrProgress for a value this build refuses.
func (db *DB) Load() (*Progress, error) {
	p := NewProgress()
	if err := db.load(p); err != nil {
		if _, ok := errors.AsType[*sqlite.Error](err); !ok {
			err = fmt.Errorf("%w: %w", ErrProgress, err)
		}
		return nil, db.fail(err)
	}
	return p, nil
}

// Save records one answered prompt of s, the course's level after it, and
// p's keying on s's keyer, all of them or none.
func (db *DB) Save(s *Sitting, a drill.Answered, p keyer.Profile) error {
	id := s.id
	err := db.change(func(tx *sql.Tx) error {
		var course int64
		if err := tx.QueryRow(`INSERT INTO course (mode, material, level) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET level = excluded.level RETURNING id`,
			string(s.Course.Kind), string(s.Course.Material), a.Next).Scan(&course); err != nil {
			return err
		}
		if id == 0 {
			var err error
			if id, err = insertSession(tx, course, s); err != nil {
				return err
			}
		}
		if err := insertItem(tx, course, id, a); err != nil {
			return err
		}
		if h := p[s.Keyer]; h != nil {
			return saveHand(tx, s.Keyer, h)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.id = id
	return nil
}

// Clear deletes what Progress.Clear deletes for each of courses, all of them
// or none.
func (db *DB) Clear(courses ...drill.Course) error {
	return db.change(func(tx *sql.Tx) error {
		for _, c := range courses {
			if c.Material != "" {
				if _, err := tx.Exec("DELETE FROM course WHERE mode = ? AND material = ?", string(c.Kind), string(c.Material)); err != nil {
					return err
				}
				continue
			}
			if _, err := tx.Exec("DELETE FROM course WHERE mode = ?", string(c.Kind)); err != nil {
				return err
			}
			if c.Kind == drill.Send {
				if _, err := tx.Exec("DELETE FROM keyer"); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ClearAll deletes all progress, the keying included, and keeps the settings.
func (db *DB) ClearAll() error {
	return db.change(func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM course; DELETE FROM keyer")
		return err
	})
}

// UpdateCheck returns the time of the last update check that got an answer and
// the release it named, or zero values before the first.
func (db *DB) UpdateCheck() (checked time.Time, latest string, err error) {
	err = db.each("SELECT checked, latest FROM update_check", nil, func(rows *sql.Rows) error {
		var at string
		if err := rows.Scan(&at, &latest); err != nil {
			return err
		}
		var err error
		checked, err = time.Parse(time.RFC3339, at)
		return err
	})
	if err != nil {
		return time.Time{}, "", db.fail(err)
	}
	return checked, latest, nil
}

// SaveUpdateCheck saves what UpdateCheck returns.
func (db *DB) SaveUpdateCheck(checked time.Time, latest string) error {
	return db.change(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT OR REPLACE INTO update_check (id, checked, latest) VALUES (1, ?, ?)",
			checked.UTC().Format(time.RFC3339), latest)
		return err
	})
}

// Check reads the whole database and returns ErrFormat when it is damaged.
func (db *DB) Check() error {
	var result string
	if err := db.db.QueryRow("PRAGMA quick_check(1)").Scan(&result); err != nil {
		return db.fail(err)
	}
	if result != "ok" {
		return db.fail(fmt.Errorf("%w: %s", ErrFormat, result))
	}
	return nil
}

// Backup writes a copy of the database to path, readable by the user alone,
// in place of any database there. A copy that fails leaves that one as it
// was.
func (db *DB) Backup(path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer func() { _ = os.Remove(f.Name()) }()
	defer func() { _ = f.Close() }()
	// SQLite writes into the empty file, which keeps the mode CreateTemp gave
	// it.
	if _, err := db.db.Exec("VACUUM INTO ?", f.Name()); err != nil {
		return db.fail(err)
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	if err := move(f.Name(), path); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

// Close closes the database.
func (db *DB) Close() error {
	if err := db.db.Close(); err != nil {
		return db.fail(err)
	}
	return nil
}

// prepare checks that the file is one of morse's, or creates the tables in
// an empty one, and turns on the write-ahead log.
func (db *DB) prepare() error {
	empty, err := db.empty()
	if err != nil {
		return err
	}
	if empty {
		if err := db.change(func(tx *sql.Tx) error {
			_, err := tx.Exec(fmt.Sprintf("PRAGMA application_id = %d; PRAGMA user_version = %d; %s", applicationID, format, schema))
			return err
		}); err != nil {
			return err
		}
	}
	_, err = db.db.Exec("PRAGMA journal_mode = WAL")
	return err
}

// empty reports whether the file holds nothing yet, and returns ErrFormat
// when it holds anything but a database of this format.
func (db *DB) empty() (bool, error) {
	var id, version, tables int
	if err := db.db.QueryRow(`SELECT (SELECT application_id FROM pragma_application_id),
		(SELECT user_version FROM pragma_user_version), (SELECT count(*) FROM sqlite_schema)`).Scan(&id, &version, &tables); err != nil {
		return false, err
	}
	switch {
	case id == 0 && version == 0 && tables == 0:
		return true, nil
	case id != applicationID:
		return false, fmt.Errorf("%w: another program's", ErrFormat)
	case version != format:
		return false, fmt.Errorf("%w: format %d, want %d", ErrFormat, version, format)
	}
	return false, nil
}

// change runs do in a transaction.
func (db *DB) change(do func(*sql.Tx) error) error {
	tx, err := db.db.Begin()
	if err != nil {
		return db.fail(err)
	}
	if err := do(tx); err != nil {
		_ = tx.Rollback()
		return db.fail(err)
	}
	if err := tx.Commit(); err != nil {
		return db.fail(err)
	}
	return nil
}

// load reads all progress into p, which is empty.
func (db *DB) load(p *Progress) error {
	ids, err := db.loadCourses(p)
	if err != nil {
		return err
	}
	for c, id := range ids {
		if err := db.loadAnswers(id, p.Courses[c]); err != nil {
			return err
		}
	}
	return db.loadKeying(p)
}

// loadCourses adds the record of every course to p, with its order and
// level alone, and returns the courses' rows.
func (db *DB) loadCourses(p *Progress) (map[drill.Course]int64, error) {
	ids := map[drill.Course]int64{}
	return ids, db.each("SELECT id, mode, material, level FROM course", nil, func(rows *sql.Rows) error {
		var id int64
		var mode, material string
		var level int
		if err := rows.Scan(&id, &mode, &material, &level); err != nil {
			return err
		}
		c, err := course(mode, material)
		if err != nil {
			return err
		}
		r := &drill.Record{Standing: koch.Standing{Level: level}, Stats: map[rune]*drill.CharStats{}}
		r.Fit(c, base)
		p.Courses[c], ids[c] = r, id
		return nil
	})
}

// loadAnswers fills r with the answers of the course in row id: the window at
// its level, and the latest results of each character in its order.
func (db *DB) loadAnswers(id int64, r *drill.Record) error {
	err := db.each("SELECT correct FROM answer WHERE course = ? AND level = ? ORDER BY id DESC LIMIT ?",
		[]any{id, r.Standing.Level, koch.Window}, func(rows *sql.Rows) error {
			var correct bool
			err := rows.Scan(&correct)
			r.Standing.Recent = append(r.Standing.Recent, correct)
			return err
		})
	if err != nil {
		return err
	}
	slices.Reverse(r.Standing.Recent)
	for _, char := range r.Standing.Order {
		stats := &drill.CharStats{}
		err := db.each("SELECT correct, response_ms FROM result WHERE course = ? AND character = ? ORDER BY id DESC LIMIT ?",
			[]any{id, code.Label(string(char)), drill.HistoryLength}, func(rows *sql.Rows) error {
				var res drill.CharResult
				var ms sql.NullInt64
				err := rows.Scan(&res.Correct, &ms)
				res.Response = time.Duration(ms.Int64) * time.Millisecond
				stats.Results = append(stats.Results, res)
				return err
			})
		if err != nil {
			return err
		}
		if len(stats.Results) > 0 {
			slices.Reverse(stats.Results)
			r.Stats[char] = stats
		}
	}
	return nil
}

func (db *DB) loadKeying(p *Progress) error {
	err := db.each("SELECT name, dit_ms FROM keyer", nil, func(rows *sql.Rows) error {
		var name string
		var ms sql.NullFloat64
		err := rows.Scan(&name, &ms)
		p.Profile()[keyer.Kind(name)] = &keyer.Hand{Dit: time.Duration(math.Round(ms.Float64 * float64(time.Millisecond)))}
		return err
	})
	if err != nil {
		return err
	}
	err = db.each("SELECT name, part, dits, spread FROM rhythm JOIN keyer ON keyer = name", nil, func(rows *sql.Rows) error {
		var name, part string
		var s keyer.Spread
		if err := rows.Scan(&name, &part, &s.Dits, &s.Spread); err != nil {
			return err
		}
		h := p.Keying[keyer.Kind(name)]
		if h.Rhythm == nil {
			h.Rhythm = keyer.Rhythm{}
		}
		h.Rhythm[keyer.Part(part)] = s
		return nil
	})
	if err != nil {
		return err
	}
	return p.Keying.Validate()
}

// each runs query and calls row for each row it returns. The database has one
// connection, so row makes no query of its own.
func (db *DB) each(query string, args []any, row func(*sql.Rows) error) error {
	rows, err := db.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := row(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// fail names the file in err, once, and marks an error that says the file is
// no database or a damaged one as ErrFormat.
func (db *DB) fail(err error) error {
	if e, ok := errors.AsType[*sqlite.Error](err); ok {
		// The low byte of an extended result code is its primary code.
		if c := e.Code() & 0xff; c == sqlite3.SQLITE_NOTADB || c == sqlite3.SQLITE_CORRUPT {
			err = fmt.Errorf("%w: %w", ErrFormat, err)
		}
	}
	prefix := "store: " + db.path + ": "
	if strings.HasPrefix(err.Error(), prefix) {
		return err
	}
	return fmt.Errorf("%s%w", prefix, err)
}

// SetAside renames the file at path, which no DB has open, to backup, in place
// of any database there.
func SetAside(path, backup string) error {
	if err := move(path, backup); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

// move renames the database at from to to. The files SQLite keeps beside a
// database, its log and the log's index, go with it, and any beside to go
// first: SQLite would apply an old log to the new file. When the database
// cannot move, its log stays with it.
func move(from, to string) error {
	beside := []string{"-wal", "-shm"}
	for _, suffix := range beside {
		if err := os.Remove(to + suffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for i, suffix := range append(beside, "") {
		if err := os.Rename(from+suffix, to+suffix); err != nil && (suffix == "" || !errors.Is(err, fs.ErrNotExist)) {
			for _, moved := range beside[:i] {
				_ = os.Rename(to+moved, from+moved)
			}
			return err
		}
	}
	return nil
}

// makePrivate makes a missing file at path, and its directory, readable by
// the user alone. SQLite gives its log the mode of the file. For a file that
// exists it returns the error that keeps the user from writing it.
func makePrivate(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := regular(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) // #nosec G304 -- the path is the user's own file.
	if err != nil {
		return err
	}
	return f.Close()
}

// regular returns an error unless path names a file that exists and is no
// directory or device.
func regular(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return &os.PathError{Op: "open", Path: path, Err: errors.New("not a file")}
	}
	return nil
}

// connect returns a DB on the file at path, which SQLite opens in mode, "rw"
// or "ro", at the first query.
func connect(path, mode string) (*DB, error) {
	name, err := dsn(path, mode)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	conn, err := sql.Open("sqlite", name)
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", path, err)
	}
	conn.SetMaxOpenConns(1)
	return &DB{path: path, db: conn}, nil
}

// dsn returns the driver's name for the file at path: a URI, so that the path
// may hold any character. A power failure can lose the newest answers with
// synchronous at NORMAL, and leaves the database whole.
func dsn(path, mode string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.ToSlash(abs)
	if !strings.HasPrefix(abs, "/") {
		// A Windows path starts with its drive.
		abs = "/" + abs
	}
	q := url.Values{"mode": {mode}, "_pragma": {"busy_timeout(1000)", "foreign_keys(1)", "synchronous(NORMAL)"}}
	return (&url.URL{Scheme: "file", Path: abs, RawQuery: q.Encode()}).String(), nil
}

// course returns the course a row names, or an error when no mode plays it.
func course(mode, material string) (drill.Course, error) {
	kind, err := drill.ParseKind(mode)
	if err != nil {
		return drill.Course{}, err
	}
	m, err := drill.ParseMaterial(material)
	if err != nil {
		return drill.Course{}, err
	}
	return drill.Course{Kind: kind, Material: m}, drill.CheckOffered(kind, m, func(m drill.Material) string { return string(m) })
}

func insertSession(tx *sql.Tx, course int64, s *Sitting) (int64, error) {
	fwpm := s.Speed.WPM
	if s.Speed.Farnsworth() {
		fwpm = s.Speed.FWPM
	}
	res, err := tx.Exec("INSERT INTO session (course, started, wpm, fwpm, keyer) VALUES (?, ?, ?, ?, ?)",
		course, s.Started.UTC().Format(time.RFC3339), s.Speed.WPM, fwpm, null(string(s.Keyer)))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func insertItem(tx *sql.Tx, course, session int64, a drill.Answered) error {
	res, err := tx.Exec("INSERT INTO item (session, sent, answered) VALUES (?, ?, ?)", session, a.Sent, a.Text)
	if err != nil {
		return err
	}
	item, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for _, correct := range a.Answers {
		if _, err := tx.Exec("INSERT INTO answer (item, course, level, correct) VALUES (?, ?, ?, ?)",
			item, course, a.Level, correct); err != nil {
			return err
		}
	}
	for _, r := range a.Results {
		if _, err := tx.Exec("INSERT INTO result (item, course, character, correct, response_ms) VALUES (?, ?, ?, ?, ?)",
			item, course, code.Label(string(r.Char)), r.Correct, null(r.Response.Milliseconds())); err != nil {
			return err
		}
	}
	return nil
}

func saveHand(tx *sql.Tx, k keyer.Kind, h *keyer.Hand) error {
	if _, err := tx.Exec("INSERT INTO keyer (name, dit_ms) VALUES (?, ?) ON CONFLICT DO UPDATE SET dit_ms = excluded.dit_ms",
		string(k), null(float64(h.Dit)/float64(time.Millisecond))); err != nil {
		return err
	}
	for part, s := range h.Rhythm {
		if _, err := tx.Exec(`INSERT INTO rhythm (keyer, part, dits, spread) VALUES (?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET dits = excluded.dits, spread = excluded.spread`,
			string(k), string(part), s.Dits, s.Spread); err != nil {
			return err
		}
	}
	return nil
}

// null stores the zero value as NULL.
func null[T comparable](v T) sql.Null[T] {
	var zero T
	return sql.Null[T]{V: v, Valid: v != zero}
}
