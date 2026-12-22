// Package store saves settings and training progress as JSON in the user's
// config directory, starts drill sessions from that progress, and says when
// a course opens.
package store

import (
	"fmt"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/jsonfile"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
)

// version is the progress file format that Load accepts and Save writes.
const version = 3

// base is the order the courses take their characters from, all but
// Prosigns, whose material has an order of its own.
const base = koch.Order

// File is the whole progress file.
type File struct {
	Version int `json:"version"`
	// Courses is keyed by drill.Course.Key.
	Courses map[string]*drill.Record `json:"courses"`
	// Keying is what the Send drills learned of the learner's keying, for
	// every Send material, or nil until a Send drill starts.
	Keying keyer.Profile `json:"keying,omitempty"`
}

// NewFile returns empty progress, as Load gives for a missing file.
func NewFile() *File {
	return &File{Version: version, Courses: map[string]*drill.Record{}}
}

// Profile returns the keying profile, starting an empty one when the file
// has none.
func (f *File) Profile() keyer.Profile {
	if f.Keying == nil {
		f.Keying = keyer.Profile{}
	}
	return f.Keying
}

// Standing returns c's standing, or the standing a new course starts with
// when the file has none, without adding a record.
func (f *File) Standing(c drill.Course) koch.Standing { return f.record(c).Standing }

// Started reports whether course c holds an answer. Its standing cannot
// say, since a new level empties the answers Accuracy counts.
func (f *File) Started(c drill.Course) bool { return len(f.record(c).Stats) > 0 }

// Held returns how many recent answers to c's newest character are right,
// and whether they alone keep the next character locked.
func (f *File) Held(c drill.Course) (right int, held bool) { return f.record(c).Held() }

// Clear deletes the progress of course c, or of every course of c's mode
// when c has no material. Clearing all of Send clears the keying profile
// too; clearing one Send course keeps it.
func (f *File) Clear(c drill.Course) {
	if c.Material != "" {
		delete(f.Courses, c.Key())
		return
	}
	if c.Kind == drill.Send {
		f.Keying = nil
	}
	for key := range f.Courses {
		// Load accepts only keys that parse.
		if k, _ := drill.ParseCourse(key); k.Kind == c.Kind {
			delete(f.Courses, key)
		}
	}
}

// ClearAll deletes all progress, the keying profile included.
func (f *File) ClearAll() {
	clear(f.Courses)
	f.Keying = nil
}

// record returns the record for c, or a new one it does not add:
// drill.NewCourseRecord gives the order c's material takes from base and the
// level its course starts at.
func (f *File) record(c drill.Course) *drill.Record {
	if r, ok := f.Courses[c.Key()]; ok {
		return r
	}
	return drill.NewCourseRecord(c, base)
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
