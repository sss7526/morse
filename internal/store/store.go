// Package store saves settings and training progress as JSON in the user's
// config directory.
package store

import (
	"fmt"

	"github.com/sss7526/morse/internal/configfile"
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

// Clear deletes the progress of course c, or of every course of c's mode
// when c has no material.
func (f *File) Clear(c drill.Course) {
	if c.Material != "" {
		delete(f.Modes, c.Key())
		return
	}
	for key := range f.Modes {
		// Load accepts only keys that parse.
		if k, _ := drill.ParseCourse(key); k.Kind == c.Kind {
			delete(f.Modes, key)
		}
	}
}

// ClearAll deletes all progress.
func (f *File) ClearAll() { clear(f.Modes) }

// DefaultPath returns morse/progress.json under os.UserConfigDir.
func DefaultPath() (string, error) {
	path, err := configfile.Path("progress.json")
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return path, nil
}

// Load reads the file at path. A missing file loads as empty progress.
func Load(path string) (*File, error) {
	var f File
	found, err := configfile.Read(path, &f)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	if !found {
		return &File{Version: Version, Modes: map[string]*drill.Record{}}, nil
	}
	if err := checkVersion(path, f.Version, Version); err != nil {
		return nil, err
	}
	if f.Modes == nil {
		f.Modes = map[string]*drill.Record{}
	}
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
	moveFlashGroups(f.Modes)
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

// Save writes f to path through configfile.Write, so a crash mid-write
// leaves the previous file intact.
func Save(path string, f *File) error {
	if err := configfile.Write(path, f); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

// checkVersion refuses a file at path whose format version got is not
// want, naming a missing version field as such.
func checkVersion(path string, got, want int) error {
	if got == 0 {
		return fmt.Errorf("store: %s: no version field", path)
	}
	if got != want {
		return fmt.Errorf("store: %s: format version %d, want %d", path, got, want)
	}
	return nil
}
