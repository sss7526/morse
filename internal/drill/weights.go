package drill

import (
	"slices"
	"time"

	"github.com/sss7526/morse/internal/running"
)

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
	w := weights(chars, s.record.Stats, s.newest(), last)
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

// newest returns the character the weights favor while its accuracy trails
// the others': the course's newest, or none in a My calls course, whose
// order follows the learner's list.
func (s *Session) newest() rune {
	if s.material == MyCalls {
		return 0
	}
	return s.record.Standing.Newest()
}

// weights returns one selection weight per character. A character starts at
// 1, gains up to 2 for errors and up to 1 for responding slower than the
// median, and the newest character doubles while its accuracy trails the
// others'. A character drawn twice in a row drops to zero.
func weights(chars []rune, stats map[string]*CharStats, newest rune, last []rune) []float64 {
	var responses []time.Duration
	for _, r := range chars {
		if st := stats[string(r)]; st != nil && st.Response > 0 {
			responses = append(responses, st.Response)
		}
	}
	var median time.Duration
	if len(responses) > 0 {
		slices.Sort(responses)
		median = responses[len(responses)/2]
	}

	var othersAcc float64
	others := 0
	for _, r := range chars {
		if r == newest {
			continue
		}
		if acc, ok := stats[string(r)].accuracy(); ok {
			othersAcc += acc
			others++
		}
	}
	if others > 0 {
		othersAcc /= float64(others)
	}

	w := make([]float64, len(chars))
	for i, r := range chars {
		st := stats[string(r)]
		acc, _ := st.accuracy()
		w[i] = 1 + 2*(1-acc)
		if median > 0 && st != nil && st.Response > 0 {
			w[i] += min(1, max(0, float64(st.Response)/float64(median)-1))
		}
		if r == newest && acc < othersAcc {
			w[i] *= 2
		}
	}
	if len(chars) > 1 && len(last) == 2 && last[0] == last[1] {
		if i := slices.Index(chars, last[1]); i >= 0 {
			w[i] = 0
		}
	}
	return w
}
