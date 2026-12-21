// Package kochtest holds test helpers for code that uses koch.
package kochtest

import (
	"slices"

	"github.com/sss7526/morse/internal/koch"
)

// Fill sets p's window to n right answers.
func Fill(p *koch.Progress, n int) {
	p.Recent = slices.Repeat([]bool{true}, n)
}
