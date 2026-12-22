package drill

import (
	"slices"
	"time"

	"github.com/sss7526/morse/internal/running"
)

// newestShare is the least share of the draws the newest character takes
// until it has the right answers it needs. A window of koch.Window answers
// then asks it about HistoryLength times, enough to show whether the learner
// knows it.
const newestShare = 0.2

// remember notes a character drawn, so pick can refuse a third in a row.
func (s *Session) remember(r rune) {
	s.last = running.Append(s.last, r, 2)
}

// pick draws the next character to play alone or in a group.
func (s *Session) pick() rune { return s.draw(s.last) }

// favor draws the character a whole item should hold. It skips pick's rule
// against a third repeat, which spaces out characters played one by one.
func (s *Session) favor() rune { return s.draw(nil) }

// draw chooses an unlocked character by weight, with last the characters
// drawn most recently.
func (s *Session) draw(last []rune) rune {
	chars := s.record.Standing.Characters()
	w := weights(chars, s.record.Stats, s.record.Standing.Newest(), last)
	var total float64
	for _, v := range w {
		total += v
	}
	x := s.rng.Float64() * total
	for i, v := range w {
		if x < v {
			return chars[i]
		}
		x -= v
	}
	return chars[len(chars)-1]
}

// weights returns one selection weight per character. A character starts at
// 1, and gains up to 2 for errors and up to 1 for responding slower than the
// median. The newest character then takes at least newestShare of the total
// until it has NewestNeeds right answers. A newest of 0 favors no character.
// A character drawn twice in a row drops to zero.
func weights(chars []rune, stats map[rune]*CharStats, newest rune, last []rune) []float64 {
	var responses []time.Duration
	for _, r := range chars {
		if response := stats[r].response(); response > 0 {
			responses = append(responses, response)
		}
	}
	var median time.Duration
	if len(responses) > 0 {
		slices.Sort(responses)
		median = responses[len(responses)/2]
	}

	w := make([]float64, len(chars))
	for i, r := range chars {
		w[i] = 1 + 2*(1-stats[r].accuracy())
		if response := stats[r].response(); response > 0 {
			w[i] += min(1, max(0, float64(response)/float64(median)-1))
		}
	}
	if i := slices.Index(chars, newest); i >= 0 && stats[newest].right() < NewestNeeds {
		others := -w[i]
		for _, v := range w {
			others += v
		}
		w[i] = max(w[i], others*newestShare/(1-newestShare))
	}
	if len(chars) > 1 && len(last) == 2 && last[0] == last[1] {
		if i := slices.Index(chars, last[1]); i >= 0 {
			w[i] = 0
		}
	}
	return w
}
