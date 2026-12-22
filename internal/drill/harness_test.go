package drill

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/testutil"
)

const (
	letterOrder       = "KMURESNAPTLWIJZFOYVGQHBCDX"
	callsignOrder     = "KMURESNAPTLWIJZFOYVG5/Q92H38B47C1D60X"
	qcodeOrder        = "KMURSNPTLZOYVGQHBX"
	abbreviationOrder = "KMURESNAPTWIFOGLYV5H8BCQDX37"
)

var (
	listenCharacters = Course{Kind: Listen, Material: Characters}
	readCharacters   = Course{Kind: Read, Material: Characters}
	sendCharacters   = Course{Kind: Send, Material: Characters}
	listenProsigns   = Course{Kind: Listen, Material: Prosigns}
)

// every lists the materials in the material table's order.
var every = []Material{Characters, Groups, Prosigns, Words, Callsigns, MyCalls, QCodes, Abbreviations}

var listenCalls = Course{Kind: Listen, Material: MyCalls}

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

// learn fills r's window to n right answers and gives its newest character
// the right answers it needs, so a full window unlocks the next one.
func learn(r *Record, n int) {
	kochtest.Fill(&r.Standing, n)
	r.Stats[r.Standing.Newest()] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, NewestNeeds)}
}

// callsSession starts a My calls session over list, with known as the record
// passed to Know when it is not nil.
func callsSession(t *testing.T, list content.CallList, known *Record, length int) (*Session, *Record) {
	t.Helper()
	record := NewCourseRecord(listenCalls, koch.Order)
	s, err := NewCallsSession(Listen, list, record, koch.Order, length, testutil.Rand(1, 2))
	require.NoError(t, err)
	if known != nil {
		s.Know(known)
	}
	return s, record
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
