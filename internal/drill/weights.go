package drill

import (
	"slices"
	"time"

	"github.com/sss7526/morse/internal/window"
)

const (
	// newestShare is the share of the draws the newest character is raised to
	// until it has the right answers it needs. A window of koch.Window answers
	// then asks it about HistoryLength times, enough to show whether the
	// learner knows it.
	newestShare = 0.2
	// lookalikeShare is the share of the draws the newest character's
	// lookalikes are raised to, split evenly, until each has the right answers
	// it needs.
	lookalikeShare = 0.3
	// unaskedFactor multiplies the weight of a character the session has not
	// asked for yet. At the last levels a session of 50 answers would
	// otherwise leave out more than a quarter of the characters.
	unaskedFactor = 3
)

// remember notes a character drawn, so pick can refuse a third in a row.
func (s *Session) remember(r rune) {
	s.last = window.Append(s.last, r, 2)
}

// pick draws the next character to play alone or in a group, or the one a
// whole item should hold.
func (s *Session) pick() rune {
	chars := s.record.Standing.Characters()
	w := weights(s.record, s.last, s.asked)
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

// weights returns one selection weight per unlocked character of r. A
// character starts at 1, and gains up to 2 for errors and up to 1 for
// responding slower than the median. One missing from asked then weighs
// unaskedFactor times as much. The newest character takes about newestShare
// of the total until it has NewestNeeds right answers, and its unsettled
// lookalikes split about lookalikeShare, or more when their own weights are
// higher. A character drawn twice in a row drops to zero.
func weights(r *Record, last []rune, asked map[rune]bool) []float64 {
	chars, stats := r.Standing.Characters(), r.Stats
	var responses []time.Duration
	for _, c := range chars {
		if response := stats[c].response(); response > 0 {
			responses = append(responses, response)
		}
	}
	var median time.Duration
	if len(responses) > 0 {
		slices.Sort(responses)
		median = responses[len(responses)/2]
	}

	w := make([]float64, len(chars))
	for i, c := range chars {
		w[i] = 1 + 2*(1-stats[c].accuracy())
		if response := stats[c].response(); response > 0 {
			w[i] += min(1, max(0, float64(response)/float64(median)-1))
		}
		if !asked[c] {
			w[i] *= unaskedFactor
		}
	}
	favor(w, chars, r)
	if len(chars) > 1 && len(last) == 2 && last[0] == last[1] {
		if i := slices.Index(chars, last[1]); i >= 0 {
			w[i] = 0
		}
	}
	return w
}

// favor raises the weights w of the newest of chars and of its lookalikes in
// r to their shares of the total, for those that still need right answers. One
// that already weighs more keeps its weight, which lowers the others' shares.
func favor(w []float64, chars []rune, r *Record) {
	shares := map[rune]float64{}
	if newest := r.Standing.Newest(); newest != 0 && r.Stats[newest].right() < NewestNeeds {
		shares[newest] = newestShare
	}
	unsettled := r.unsettled()
	for _, c := range unsettled {
		shares[c] = lookalikeShare / float64(len(unsettled))
	}
	var others float64
	rest := 1.0
	for i, c := range chars {
		if share, ok := shares[c]; ok {
			rest -= share
		} else {
			others += w[i]
		}
	}
	for i, c := range chars {
		w[i] = max(w[i], others/rest*shares[c])
	}
}
