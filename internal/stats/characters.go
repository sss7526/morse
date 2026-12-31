package stats

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/sss7526/morse/internal/store"
)

const (
	// Recent is how many of its latest answers a character's score covers.
	Recent = 100
	// changeErrors is how many standard errors apart two scores of Recent
	// answers must be to count as a change. Two scores of an unchanged 85%
	// pass it about once in a hundred.
	changeErrors = 2.5
	// maxMistakes is how many mistaken characters a Character names, and
	// minMistakes how often one must occur.
	maxMistakes = 2
	minMistakes = 2
)

// Character is one character's record in a course, over its last Recent
// answers.
type Character struct {
	Label          string
	Answers, Right int
	// Response is the median time of the right answers, 0 when none is timed.
	Response time.Duration
	// Change is the difference in percentage points from the Recent answers
	// before, 0 when there are fewer or the difference may be chance.
	Change int
	// Mistaken holds what the learner answered instead, the most frequent
	// first.
	Mistaken []Mistake
}

// Mistake is a character answered in place of another.
type Mistake struct {
	Label string
	Count int
}

// Characters returns the record of each of labels that has an answer, the
// weakest first. labels are in course order, and answers the oldest first.
func Characters(answers []store.CharAnswer, labels []string) []Character {
	byChar := map[string][]store.CharAnswer{}
	for _, a := range answers {
		byChar[a.Char] = append(byChar[a.Char], a)
	}
	var out []Character
	for _, label := range labels {
		if own := byChar[label]; len(own) > 0 {
			out = append(out, newCharacter(label, own))
		}
	}
	slices.SortStableFunc(out, func(a, b Character) int { return cmp.Compare(a.strength(), b.strength()) })
	return out
}

func newCharacter(label string, answers []store.CharAnswer) Character {
	split := max(0, len(answers)-Recent)
	recent, before := answers[split:], answers[max(0, split-Recent):split]
	c := Character{Label: label, Answers: len(recent), Right: right(recent), Mistaken: mistakes(recent)}
	c.Response = median(responses(recent))
	if len(before) == Recent {
		c.Change = change(c.Right, right(before))
	}
	return c
}

// strength orders characters by their score. It counts one more right and one
// more wrong answer, which keeps a new character with a single mistake from
// ranking as the weakest.
func (c Character) strength() float64 { return float64(c.Right+1) / float64(c.Answers+2) }

func right(answers []store.CharAnswer) int {
	n := 0
	for _, a := range answers {
		if a.Correct {
			n++
		}
	}
	return n
}

// change returns now less before, two counts among Recent answers, in
// percentage points, or 0 when the difference may be chance.
func change(now, before int) int {
	share := float64(now+before) / (2 * Recent)
	deviation := math.Sqrt(share * (1 - share) * 2 / Recent)
	difference := float64(now-before) / Recent
	if math.Abs(difference) <= changeErrors*deviation {
		return 0
	}
	return int(math.Round(100 * difference))
}

func mistakes(answers []store.CharAnswer) []Mistake {
	counts := map[string]int{}
	for _, a := range answers {
		if a.Mistaken != "" {
			counts[a.Mistaken]++
		}
	}
	var out []Mistake
	for label, n := range counts {
		if n >= minMistakes {
			out = append(out, Mistake{label, n})
		}
	}
	slices.SortFunc(out, func(a, b Mistake) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
	})
	return out[:min(len(out), maxMistakes)]
}

// Response returns the median time of the latest Recent timed answers, or 0
// when none is timed. Only right answers are.
func Response(answers []store.CharAnswer) time.Duration {
	timed := responses(answers)
	return median(timed[max(0, len(timed)-Recent):])
}

// responses returns the times of the timed answers.
func responses(answers []store.CharAnswer) []time.Duration {
	var out []time.Duration
	for _, a := range answers {
		if a.Response > 0 {
			out = append(out, a.Response)
		}
	}
	return out
}
