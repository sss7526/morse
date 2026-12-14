// Package store saves settings and training progress as JSON in the user's
// config directory.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sss7526/morse/internal/drill"
)

// Version is the progress file format that Load accepts and Save writes.
const Version = 1

// File is the whole progress file.
type File struct {
	Version int `json:"version"`
	// Modes is keyed by drill.Kind.
	Modes map[drill.Kind]*drill.Record `json:"modes"`
}

// Record returns the record for kind, creating one in order when the file
// has none.
func (f *File) Record(kind drill.Kind, order string) *drill.Record {
	if r, ok := f.Modes[kind]; ok {
		return r
	}
	r := drill.NewRecord(order)
	f.Modes[kind] = r
	return r
}

// Reset deletes the progress of each kind, or of every mode when kinds is
// empty.
func (f *File) Reset(kinds ...drill.Kind) {
	if len(kinds) == 0 {
		clear(f.Modes)
		return
	}
	for _, k := range kinds {
		delete(f.Modes, k)
	}
}

// DefaultPath returns morse/progress.json under os.UserConfigDir.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return filepath.Join(dir, "morse", "progress.json"), nil
}

// Load reads the file at path. A missing file loads as empty progress.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the path is the user's own progress file.
	if errors.Is(err, fs.ErrNotExist) {
		return &File{Version: Version, Modes: map[drill.Kind]*drill.Record{}}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("store: %s: %w", path, err)
	}
	if f.Version != Version {
		return nil, fmt.Errorf("store: %s: format version %d, want %d", path, f.Version, Version)
	}
	if f.Modes == nil {
		f.Modes = map[drill.Kind]*drill.Record{}
	}
	for kind, r := range f.Modes {
		if r == nil {
			return nil, fmt.Errorf("store: %s: mode %q has no record", path, kind)
		}
		if r.Stats == nil {
			r.Stats = map[string]*drill.CharStats{}
		}
		if err := r.Validate(); err != nil {
			return nil, fmt.Errorf("store: %s: mode %q: %w", path, kind, err)
		}
	}
	return &f, nil
}

// Save writes f to path through a temporary file in the same directory and a
// rename, so a crash mid-write leaves the previous file intact.
func Save(path string, f *File) error {
	return writeJSON(path, f)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("store: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("store: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}
