// Package kochtest holds test helpers for code that uses koch.
package kochtest

import (
	"slices"

	"github.com/sss7526/morse/internal/koch"
)

// Fill sets the window of s to n right answers.
func Fill(s *koch.Standing, n int) {
	s.Recent = slices.Repeat([]bool{true}, n)
}
