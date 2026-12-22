// Package store saves settings and training progress as JSON in the user's
// config directory, starts drill sessions from that progress, and says when
// a course opens.
package store

import (
	"fmt"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/jsonfile"
)

// version is the progress file format that Load accepts and Save writes.
const version = 3

// File is the whole progress file.
type File struct {
	Version int `json:"version"`
	Progress
}

// NewFile returns empty progress, as Load gives for a missing file.
func NewFile() *File {
	return &File{Version: version, Progress: *NewProgress()}
}

// check refuses a file that is not this build's format: another format
// version, a course key that does not parse, a course its mode does not
// offer, a key with no record, a record that fails its own checks, or a
// keying profile that fails its own. Load reads, and Save writes, only a
// file check passes.
func (f *File) check(path string) error {
	if err := checkVersion(path, f.Version, version); err != nil {
		return err
	}
	for key, r := range f.Courses {
		c, err := drill.ParseCourse(key)
		if err != nil {
			return fmt.Errorf("store: %s: %w", path, err)
		}
		if err := drill.CheckOffered(c.Kind, c.Material, func(m drill.Material) string { return string(m) }); err != nil {
			return fmt.Errorf("store: %s: %w", path, err)
		}
		if r == nil {
			return fmt.Errorf("store: %s: course %q has no record", path, key)
		}
		if err := r.Validate(); err != nil {
			return fmt.Errorf("store: %s: course %q: %w", path, key, err)
		}
	}
	if f.Keying != nil {
		if err := f.Keying.Validate(); err != nil {
			return fmt.Errorf("store: %s: keying: %w", path, err)
		}
	}
	return nil
}

// DefaultPath returns morse/progress.json under os.UserConfigDir.
func DefaultPath() (string, error) {
	return configPath("progress.json")
}

// Load reads the file at path. A missing file loads as empty progress.
func Load(path string) (*File, error) {
	var f File
	_, found, err := jsonfile.Read(path, &f)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	if !found {
		return NewFile(), nil
	}
	if f.Courses == nil {
		f.Courses = map[string]*drill.Record{}
	}
	for key, r := range f.Courses {
		if r == nil {
			continue
		}
		if c, err := drill.ParseCourse(key); err == nil {
			r.Fit(c, base)
		}
		if r.Stats == nil {
			r.Stats = map[rune]*drill.CharStats{}
		}
	}
	if err := f.check(path); err != nil {
		return nil, err
	}
	return &f, nil
}

// Save writes f to path through jsonfile.Write, so a crash mid-write
// leaves the previous file intact. It refuses a file Load would refuse.
func Save(path string, f *File) error {
	if err := f.check(path); err != nil {
		return err
	}
	if err := jsonfile.Write(path, f); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

// configPath is jsonfile.Path with the package's error prefix.
func configPath(name string) (string, error) {
	path, err := jsonfile.Path(name)
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return path, nil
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
