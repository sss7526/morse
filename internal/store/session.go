package store

import (
	"math/rand/v2"

	"github.com/sss7526/morse/internal/drill"
)

// Start makes a session of course c, adding its record when the learner has
// none. A My calls session plays the callsigns of s; Start returns
// drill.NewCallsSession's error when they use too few characters, and adds
// no record. A session of any material but characters knows the characters
// the mode's character course has met, and introduces only the others.
func (p *Progress) Start(c drill.Course, s Settings, rng *rand.Rand) (*drill.Session, error) {
	record := p.record(c)
	var session *drill.Session
	if c.Material == drill.MyCalls {
		var err error
		if session, err = drill.NewCallsSession(c.Kind, s.Calls(), record, base, s.Session, rng); err != nil {
			return nil, err
		}
	} else {
		session = drill.NewSession(c, record, s.Session, rng)
	}
	p.Courses[c.Key()] = record
	if c.Material != drill.Characters {
		session.Know(p.Courses[drill.Course{Kind: c.Kind, Material: drill.Characters}.Key()])
	}
	return session, nil
}
