package drill

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/testutil"
)

func indexIn(text string) int {
	for i, r := range koch.Order {
		if string(r) == text {
			return i
		}
	}
	return -1
}

func TestSummary(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 3), 4, testutil.Rand(1, 2))
	answers := []struct {
		correct  bool
		response time.Duration
	}{{true, 300 * time.Millisecond}, {true, -100 * time.Millisecond}, {false, 0}, {true, 600 * time.Millisecond}}
	for _, a := range answers {
		p := next(t, s)
		s.Expect(testutil.T0)
		text := p.Word[0].Text
		if !a.correct {
			text = "Q"
		}
		_, ok := s.Answer(text, testutil.T0.Add(a.response))
		require.True(t, ok)
	}

	sum := s.Summary()

	assert.Equal(t, Listen, sum.Kind)
	assert.Equal(t, 4, sum.Answers)
	assert.Equal(t, 3, sum.Correct)
	assert.Equal(t, 300*time.Millisecond, sum.MeanResponse)
	total := 0
	for i, cs := range sum.Chars {
		total += cs.Answers
		if i > 0 {
			assert.Less(t, indexIn(sum.Chars[i-1].Text), indexIn(cs.Text), "course order")
		}
	}
	assert.Equal(t, 4, total)
}

func TestSummaryUnlockedComesFromTheSession(t *testing.T) {
	r := seen(listenCharacters, 2)
	kochtest.Fill(&r.Standing, koch.Window-1)
	s := NewSession(Course{Kind: Listen}, r, 5, testutil.Rand(1, 2))
	p := next(t, s)
	_, ok := s.Answer(p.Word[0].Text, testutil.T0)
	require.True(t, ok)

	assert.Equal(t, []rune{'U'}, s.Summary().Unlocked)
}
