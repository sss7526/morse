// Package enum parses and lists the names of choices held as strings, such
// as the drill skills and the keyer kinds.
package enum

import (
	"fmt"
	"slices"

	"github.com/dustin/go-humanize/english"
)

// Parse returns the choice in all named name. what names the kind of
// choice in the error, as in "unknown skill".
func Parse[T ~string](what, name string, all []T) (T, error) {
	if i := slices.Index(all, T(name)); i >= 0 {
		return all[i], nil
	}
	return "", fmt.Errorf("unknown %s %q, want %s", what, name, Series(all, "or"))
}

// Series returns all as a list in prose, as in "a, b or c".
func Series[T ~string](all []T, conjunction string) string {
	return english.WordSeries(Strings(all), conjunction)
}

// Strings returns all as plain strings, for a list that adds a word of its
// own, as morse reset adds "all" to the skills.
func Strings[T ~string](all []T) []string {
	out := make([]string, len(all))
	for i, v := range all {
		out[i] = string(v)
	}
	return out
}
