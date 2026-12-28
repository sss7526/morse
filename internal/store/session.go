package store

import (
	"math/rand/v2"
	"time"

	"github.com/sss7526/morse/internal/drill"
)

// Start makes a session of course c and the sitting its answers save under,
// which begins at now with the speeds of s, in Listen its noise, and in Send
// its keyer. It adds the course's record when the learner has none. A My
// calls session plays the callsigns of s; Start returns
// drill.NewCallsSession's error when they use too few characters, and adds no
// record. A session of any material but characters knows the characters the
// skill's character course has met, and introduces only the others. A phrases
// session, which signs with the callsign of s, knows the prosigns the skill's
// prosigns course has met too.
func (p *Progress) Start(c drill.Course, s Settings, now time.Time, rng *rand.Rand) (*drill.Session, *Sitting, error) {
	record := p.record(c)
	var session *drill.Session
	switch c.Material {
	case drill.MyCalls:
		var err error
		if session, err = drill.NewCallsSession(c.Skill, s.Calls(), record, base, s.Session, rng); err != nil {
			return nil, nil, err
		}
	case drill.Phrases:
		session = drill.NewPhraseSession(c.Skill, s.Callsign, record, s.Session, rng)
	default:
		session = drill.NewSession(c, record, s.Session, rng)
	}
	p.Courses[c] = record
	characters := p.Courses[drill.Course{Skill: c.Skill, Material: drill.Characters}]
	switch c.Material {
	case drill.Characters:
	case drill.Phrases:
		session.Know(characters, p.Courses[drill.Course{Skill: c.Skill, Material: drill.Prosigns}])
	default:
		session.Know(characters)
	}
	sitting := &Sitting{Course: c, Started: now, Speed: s.SpeedFor(c.Skill)}
	switch c.Skill {
	case drill.Listen:
		sitting.Noise = s.Noise
	case drill.Send:
		sitting.Keyer = s.Keyer
	}
	return session, sitting, nil
}
