package drill

import (
	"math/rand/v2"

	"github.com/sss7526/morse/internal/content"
)

// NewPhraseSession starts a session of length answers in the Phrases course
// of kind, with own, the learner's callsign or "", in the phrases that sign
// one.
func NewPhraseSession(kind Kind, own string, record *Record, length int, rng *rand.Rand) *Session {
	s := NewSession(Course{Kind: kind, Material: Phrases}, record, length, rng)
	s.src = content.Phrases.With(own)
	return s
}
