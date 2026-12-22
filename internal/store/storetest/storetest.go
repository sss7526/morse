// Package storetest holds test helpers for code that uses store.
package storetest

import (
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

// Record returns c's record in f, adding the record a new course starts
// with when f has none.
func Record(f *store.File, c drill.Course) *drill.Record {
	r, ok := f.Courses[c.Key()]
	if !ok {
		r = &drill.Record{Standing: f.Standing(c), Stats: map[string]*drill.CharStats{}}
		f.Courses[c.Key()] = r
	}
	return r
}
