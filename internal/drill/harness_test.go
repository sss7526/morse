package drill

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
)

const (
	letterOrder       = "KMURESNAPTLWIJZFOYVGQHBCDX"
	callsignOrder     = "KMURESNAPTLWIJZFOYVG5/Q92H38B47C1D60X"
	qcodeOrder        = "KMURSNPTLZOYVGQHBX"
	abbreviationOrder = "KMURESNAPTWIFOGLYV5H8BCQDX37"
	phraseOrder       = "KMURESNAPTLWIJFOYVG5Q9H38B7XCD" + string(code.AR) + "?Z" +
		string(code.SK) + string(code.KN) + string(code.BK) + "/24160"
)

var (
	listenCharacters = Course{Skill: Listen, Material: Characters}
	listenProsigns   = Course{Skill: Listen, Material: Prosigns}
	listenWords      = Course{Skill: Listen, Material: Words}
	listenCalls      = Course{Skill: Listen, Material: MyCalls}
	listenPhrases    = Course{Skill: Listen, Material: Phrases}
)

// every lists the materials in the material table's order.
var every = []Material{Characters, Groups, Prosigns, Words, Callsigns, MyCalls, QCodes, Abbreviations, Phrases}

// seen returns c's record at level, with an answer for each character
// unlocked, so sessions skip the introductions.
func seen(c Course, level int) *Record {
	r := NewCourseRecord(c, koch.Order)
	r.Standing.Level = level
	for _, ch := range r.Standing.Characters() {
		r.Stats[ch] = &CharStats{Results: []CharResult{{Correct: true}}}
	}
	return r
}

// learn fills r's window to n right answers and gives its newest character and
// every other the right answers they need, so a full window unlocks the next
// one.
func learn(r *Record, n int) {
	kochtest.Fill(&r.Standing, n)
	r.Stats[r.Standing.Newest()] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, NewestNeeds)}
	settle(r)
}

// settle gives every character of r the right answers in a row that a
// lookalike needs.
func settle(r *Record) {
	r.Streaks = map[rune]int{}
	for _, c := range r.Standing.Characters() {
		r.Streaks[c] = LookalikeNeeds
	}
}

func next(t *testing.T, s *Session) Prompt {
	t.Helper()
	p, ok := s.Next()
	require.True(t, ok)
	return p
}

// columns writes an alignment as sent/typed pairs, with _ for an empty side.
func columns(pairs []Pair) string {
	side := func(r rune) string {
		if r == 0 {
			return "_"
		}
		return string(r)
	}
	cols := make([]string, len(pairs))
	for i, p := range pairs {
		cols[i] = side(p.Sent) + side(p.Typed)
	}
	return strings.Join(cols, " ")
}

// mistaken lists what stood in for each character sent.
func mistaken(a Answered) []rune {
	var out []rune
	for _, r := range a.Results {
		out = append(out, r.Mistaken)
	}
	return out
}
