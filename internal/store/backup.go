package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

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
