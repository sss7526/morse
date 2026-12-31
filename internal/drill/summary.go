package drill

import (
	"slices"
	"time"

	"github.com/sss7526/morse/internal/koch"
)

// Summary describes a finished or stopped session.
type Summary struct {
	Course  Course
	Answers int
	Correct int
	// Late counts the prompts that ended with no answer (Session.Miss).
	Late int
	// MeanResponse averages the response times NewCharResult gives right
	// answers. It is zero for a session of items and an untimed one, which time
	// none.
	MeanResponse time.Duration
	Chars        []CharSummary
	Unlocked     []rune
	Standing     koch.Standing
	// Items counts the items answered in a session of any material but
	// characters, and FullItems those copied or keyed without an error.
	Items     int
	FullItems int
}

// CharSummary counts one character's answers in a session.
type CharSummary struct {
	Text    string
	Answers int
	Correct int
}

// Summary totals the session's answers, with characters in course order.
func (s *Session) Summary() Summary {
	sum := Summary{
		Course:    s.course,
		Answers:   s.answered,
		Correct:   s.right,
		Late:      s.late,
		Unlocked:  slices.Clone(s.unlocks),
		Standing:  s.record.Standing,
		Items:     s.items,
		FullItems: s.fullItems,
	}
	var correct int
	byChar := map[rune]*CharSummary{}
	var responses time.Duration
	for _, res := range s.results {
		cs, ok := byChar[res.Char]
		if !ok {
			cs = &CharSummary{Text: string(res.Char)}
			byChar[res.Char] = cs
		}
		cs.Answers++
		if res.Correct {
			cs.Correct++
			correct++
			responses += res.Response
		}
	}
	if correct > 0 {
		sum.MeanResponse = responses / time.Duration(correct)
	}
	for _, r := range s.record.Standing.Order {
		if cs, ok := byChar[r]; ok {
			sum.Chars = append(sum.Chars, *cs)
		}
	}
	return sum
}
