// Package storetest holds test helpers for code that uses store.
package storetest

import (
	"slices"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/store"
)

// Record returns c's record in f, adding the record a new course starts
// with when f has none.
func Record(f *store.File, c drill.Course) *drill.Record {
	r, ok := f.Courses[c.Key()]
	if !ok {
		r = &drill.Record{Standing: f.Standing(c), Stats: map[rune]*drill.CharStats{}}
		f.Courses[c.Key()] = r
	}
	return r
}

// Learn fills r's window to n right answers and gives its newest character
// the right answers it needs, so a full window unlocks the next one.
func Learn(r *drill.Record, n int) {
	kochtest.Fill(&r.Standing, n)
	r.Stats[r.Standing.Newest()] = &drill.CharStats{Results: slices.Repeat([]drill.CharResult{{Correct: true}}, drill.NewestNeeds)}
}
