package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// SetAside renames the file at path, which no DB has open, to aside, in place
// of any file there. The files SQLite keeps beside a database, its log and the
// log's index, go with it, and any beside aside go first: SQLite would apply
// an old log to another file. When the file cannot move, its log stays with
// it.
func SetAside(path, aside string) error {
	if err := move(path, aside); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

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
