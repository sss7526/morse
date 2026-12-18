package store

import (
	"math/rand/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

// Course returns c's progress, or the progress a new course starts with
// when the file has none, without adding a record.
func (f *File) Course(c drill.Course) koch.Progress { return f.record(c).Course }

// Started reports whether course c holds an answer. Its progress cannot
// say, since a new level empties the answers Accuracy counts.
func (f *File) Started(c drill.Course) bool { return len(f.record(c).Stats) > 0 }

// Opening says when a course opens: once the character course of its mode
// reaches Level.
type Opening struct {
	// Level is 0 for a course that is always open.
	Level int
	// Now is the character course's level.
	Now int
}

// Open reports whether the character course has reached Level.
func (o Opening) Open() bool { return o.Now >= o.Level }

// Opens returns when c opens.
func (f *File) Opens(c drill.Course) Opening {
	return Opening{
		Level: c.Material.Opens(base),
		Now:   f.Course(drill.Course{Kind: c.Kind, Material: drill.Characters}).Level,
	}
}

// Start makes a session of course c, adding its record when the file has
// none. A My calls session plays the callsigns of s; Start returns
// drill.NewCallsSession's error when they use too few characters, and adds
// no record. A session of any material but characters knows the characters
// the mode's character course has met, and introduces only the others.
func (f *File) Start(c drill.Course, s Settings, rng *rand.Rand) (*drill.Session, error) {
	record := f.record(c)
	var session *drill.Session
	if c.Material == drill.MyCalls {
		var err error
		if session, err = drill.NewCallsSession(c.Kind, s.Calls(), record, base, s.Session, rng); err != nil {
			return nil, err
		}
	} else {
		session = drill.NewSession(c, record, s.Session, rng)
	}
	f.Modes[c.Key()] = record
	if c.Material != drill.Characters {
		session.Know(f.Modes[drill.Course{Kind: c.Kind, Material: drill.Characters}.Key()])
	}
	return session, nil
}
