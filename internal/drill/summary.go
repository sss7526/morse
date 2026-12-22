package drill

import (
	"slices"
	"time"

	"github.com/sss7526/morse/internal/koch"
)

// Summary describes a finished or stopped session.
type Summary struct {
	Kind    Kind
	Answers int
	Correct int
	// MeanResponse averages the response times of correct answers, counting
	// early answers as zero.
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
		Kind:      s.kind,
		Answers:   s.answered,
		Correct:   s.right,
		Unlocked:  slices.Clone(s.unlocks),
		Standing:  s.record.Standing,
		Items:     s.items,
		FullItems: s.fullItems,
	}
	var correct int
	byChar := map[string]*CharSummary{}
	var responses time.Duration
	for _, res := range s.results {
		cs, ok := byChar[res.Prompt.Text]
		if !ok {
			cs = &CharSummary{Text: res.Prompt.Text}
			byChar[res.Prompt.Text] = cs
		}
		cs.Answers++
		if res.Correct {
			cs.Correct++
			correct++
			responses += max(res.Response, 0)
		}
	}
	if correct > 0 {
		sum.MeanResponse = responses / time.Duration(correct)
	}
	for _, r := range s.record.Standing.Order {
		if cs, ok := byChar[string(r)]; ok {
			sum.Chars = append(sum.Chars, *cs)
		}
	}
	return sum
}
