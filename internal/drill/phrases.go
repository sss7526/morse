package drill

import (
	"math/rand/v2"

	"github.com/sss7526/morse/internal/content"
)

// NewPhraseSession starts a session of length answers in the Phrases course
// of skill, with own, the learner's callsign or "", in the phrases that sign
// one.
func NewPhraseSession(skill Skill, own string, record *Record, length int, rng *rand.Rand) *Session {
	s := NewSession(Course{Skill: skill, Material: Phrases}, record, length, rng)
	s.src = content.Phrases.With(own)
	return s
}
