package drill

import (
	"fmt"
	"math/rand/v2"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

// NewCallsSession starts a session of length answers in the My calls course
// of skill, playing the callsigns of list. It first sets the record's order to
// the characters of base that list uses, every one open, and keeps the
// course's recent answers. The session introduces each character just before
// the first callsign that uses it. NewCallsSession returns an error when list
// uses fewer than koch.StartLevel characters of base.
func NewCallsSession(skill Skill, list content.CallList, record *Record, base string, length int, rng *rand.Rand) (*Session, error) {
	order := content.Usable(base, list.Uses)
	n := utf8.RuneCountInString(order)
	if n < koch.StartLevel {
		return nil, fmt.Errorf("drill: the callsigns use %d characters of the course order, want at least %d", n, koch.StartLevel)
	}
	record.Standing.Order, record.Standing.Level = order, 0
	s := NewSession(Course{Skill: skill, Material: MyCalls}, record, length, rng)
	s.src, s.intros, s.met = list, nil, map[rune]bool{}
	return s, nil
}
