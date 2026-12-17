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
	"slices"

	"github.com/sss7526/morse/internal/drill"
)

// Version is the progress file format that Load accepts and Save writes.
const Version = 1

// File is the whole progress file.
type File struct {
	Version int `json:"version"`
	// Modes is keyed by drill.Course.Key.
	Modes map[string]*drill.Record `json:"modes"`
}

// Record returns the record for c, creating one over the base order when the
// file has none: drill.NewCourseRecord picks the characters of base that c's
// material uses and the level its course starts at.
func (f *File) Record(c drill.Course, base string) *drill.Record {
	if r, ok := f.Modes[c.Key()]; ok {
		return r
	}
	r := drill.NewCourseRecord(c, base)
	f.Modes[c.Key()] = r
	return r
}

// Find returns the record for c, or nil when the file has none.
func (f *File) Find(c drill.Course) *drill.Record {
	return f.Modes[c.Key()]
}

// Reset deletes every course of each kind, or all progress when kinds is
// empty.
func (f *File) Reset(kinds ...drill.Kind) {
	if len(kinds) == 0 {
		clear(f.Modes)
		return
	}
	for key := range f.Modes {
		// Load accepts only keys that parse.
		c, _ := drill.ParseCourse(key)
		if slices.Contains(kinds, c.Kind) {
			delete(f.Modes, key)
		}
	}
}

// ResetCourse deletes the progress of c alone.
func (f *File) ResetCourse(c drill.Course) {
	delete(f.Modes, c.Key())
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
		return &File{Version: Version, Modes: map[string]*drill.Record{}}, nil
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
		f.Modes = map[string]*drill.Record{}
	}
	moveFlashGroups(f.Modes)
	for kind, r := range f.Modes {
		if _, err := drill.ParseCourse(kind); err != nil {
			return nil, fmt.Errorf("store: %s: %w", path, err)
		}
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

// moveFlashGroups moves the read:groups course, which only the Flash row
// plays, to flash:groups, unless modes already holds a flash:groups course.
func moveFlashGroups(modes map[string]*drill.Record) {
	from := drill.Course{Kind: drill.Read, Material: drill.Groups}.Key()
	to := drill.Course{Kind: drill.Flash, Material: drill.Groups}.Key()
	r, ok := modes[from]
	if _, taken := modes[to]; !ok || taken {
		return
	}
	modes[to] = r
	delete(modes, from)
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
