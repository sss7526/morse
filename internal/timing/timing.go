// Package timing lays out encoded words as key-down and key-up spans at a
// given speed, on the PARIS standard with optional Farnsworth spacing.
package timing

import (
	"time"

	"github.com/sss7526/morse/internal/code"
)

// Span is a stretch of key-down (tone) or key-up (silence).
type Span struct {
	Down     bool
	Duration time.Duration
}

// TextTimeline encodes text and lays it out at speed s. It returns
// code.Encode's error for text with no Morse, and then ErrSpeed's.
func TextTimeline(text string, s Speed) ([]Span, error) {
	words, err := code.Encode(text)
	if err != nil {
		return nil, err
	}
	d, err := s.Durations()
	if err != nil {
		return nil, err
	}
	return Timeline(words, d), nil
}

// Timeline lays out words as alternating key-down and key-up spans. It starts
// at the first element's key-down and ends at the last element's key-up
// edge, so callers add any silence before or after.
func Timeline(words []code.Word, d Durations) []Span {
	var spans []Span
	gap := func(length time.Duration) {
		if len(spans) > 0 {
			spans = append(spans, Span{Duration: length})
		}
	}
	for wi, word := range words {
		for si, sym := range word {
			for ei, el := range sym.Pattern {
				switch {
				case ei > 0:
					gap(d.ElementGap)
				case si > 0:
					gap(d.CharGap)
				case wi > 0:
					gap(d.wordGap)
				}
				spans = append(spans, Span{Down: true, Duration: d.Mark(el == code.Dah)})
			}
		}
	}
	return spans
}

// Total returns the summed length of spans.
func Total(spans []Span) time.Duration {
	var total time.Duration
	for _, s := range spans {
		total += s.Duration
	}
	return total
}
