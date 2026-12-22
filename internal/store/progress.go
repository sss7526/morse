package store

import (
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
)

// base is the order the courses take their characters from, all but
// Prosigns, whose material has an order of its own.
const base = koch.Order

// Progress is a learner's progress in memory, which the drills read and
// change.
type Progress struct {
	// Courses is keyed by drill.Course.Key.
	Courses map[string]*drill.Record `json:"courses"`
	// Keying is what the Send drills learned of the learner's keying, for
	// every Send material, or nil until a Send drill starts.
	Keying keyer.Profile `json:"keying,omitempty"`
}

// NewProgress returns the progress of a learner who has answered nothing.
func NewProgress() *Progress {
	return &Progress{Courses: map[string]*drill.Record{}}
}

// Profile returns the keying profile, starting an empty one when there is
// none.
func (p *Progress) Profile() keyer.Profile {
	if p.Keying == nil {
		p.Keying = keyer.Profile{}
	}
	return p.Keying
}

// Standing returns c's standing, or the standing a new course starts with
// when c has no record, without adding one.
func (p *Progress) Standing(c drill.Course) koch.Standing { return p.record(c).Standing }

// Started reports whether course c holds an answer. Its standing cannot
// say, since a new level empties the answers Accuracy counts.
func (p *Progress) Started(c drill.Course) bool { return len(p.record(c).Stats) > 0 }

// Held returns how many recent answers to c's newest character are right,
// and whether they alone keep the next character locked.
func (p *Progress) Held(c drill.Course) (right int, held bool) { return p.record(c).Held() }

// Clear deletes the progress of course c, or of every course of c's mode
// when c has no material. Clearing all of Send clears the keying profile
// too; clearing one Send course keeps it.
func (p *Progress) Clear(c drill.Course) {
	if c.Material != "" {
		delete(p.Courses, c.Key())
		return
	}
	if c.Kind == drill.Send {
		p.Keying = nil
	}
	for key := range p.Courses {
		// Load accepts only keys that parse.
		if k, _ := drill.ParseCourse(key); k.Kind == c.Kind {
			delete(p.Courses, key)
		}
	}
}

// ClearAll deletes all progress, the keying profile included.
func (p *Progress) ClearAll() {
	clear(p.Courses)
	p.Keying = nil
}

// record returns the record for c, or a new one it does not add:
// drill.NewCourseRecord gives the order c's material takes from base and the
// level its course starts at.
func (p *Progress) record(c drill.Course) *drill.Record {
	if r, ok := p.Courses[c.Key()]; ok {
		return r
	}
	return drill.NewCourseRecord(c, base)
}
