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
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const (
	// applicationID marks a SQLite file as morse's: "mors" in ASCII.
	applicationID = 0x6d6f7273
	// format is the version of schema.sql.
	format = 2
)

// maxLinks is how many links Target follows before it takes them for a loop.
const maxLinks = 40

//go:embed schema.sql
var schema string

// ErrFormat reports a file that holds no database this build can read: no
// database at all, a damaged one, another program's, or one of another
// format.
var ErrFormat = errors.New("not a morse database this version can read")

// DB is a learner's database.
type DB struct {
	path string
	db   *sql.DB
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

// DefaultPath returns morse/morse.db under os.UserConfigDir.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return filepath.Join(dir, "morse", "morse.db"), nil
}

// Target follows the links at path to the file they lead to, which may be
// missing. It returns path when it is no link.
func Target(path string) string {
	for range maxLinks {
		target, err := os.Readlink(path)
		if err != nil {
			break
		}
		if !filepath.IsAbs(target) {
			// The system reads .. in target from the folder that holds the
			// link, which path may reach through a link of its own.
			dir := filepath.Dir(path)
			if real, err := filepath.EvalSymlinks(dir); err == nil {
				dir = real
			}
			target = filepath.Join(dir, target)
		}
		path = target
	}
	return path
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
