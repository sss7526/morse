// Package storetest holds test helpers for code that uses store.
package storetest

import (
	"slices"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/store"
)

// Record returns c's record in p, adding the record a new course starts
// with when p has none.
func Record(p *store.Progress, c drill.Course) *drill.Record {
	r, ok := p.Courses[c]
	if !ok {
		r = &drill.Record{Standing: p.Standing(c), Stats: map[rune]*drill.CharStats{}}
		p.Courses[c] = r
	}
	return r
}

// Learn fills r's window to n right answers and gives its newest character and
// every other the right answers they need, so a full window unlocks the next
// one.
func Learn(r *drill.Record, n int) {
	kochtest.Fill(&r.Standing, n)
	r.Stats[r.Standing.Newest()] = &drill.CharStats{Results: slices.Repeat([]drill.CharResult{{Correct: true}}, drill.NewestNeeds)}
	r.Streaks = map[rune]int{}
	for _, char := range r.Standing.Characters() {
		r.Streaks[char] = drill.LookalikeNeeds
	}
}
