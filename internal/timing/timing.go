// Package timing lays out encoded words as key-down and key-up spans at a
// given speed, on the PARIS standard with optional Farnsworth spacing.
package timing

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/sss7526/morse/internal/code"
)

// Speed holds a character speed and an optional Farnsworth effective speed,
// both in words per minute.
type Speed struct {
	WPM float64
	// FWPM stretches the character and word gaps so that text averages this
	// speed. Zero means WPM.
	FWPM float64
}

// Farnsworth reports whether FWPM stretches the gaps: a value between 0 and
// WPM. Durations treats 0 and WPM alike.
func (s Speed) Farnsworth() bool { return s.FWPM > 0 && s.FWPM < s.WPM }

// Durations holds the element and gap lengths for one Speed.
type Durations struct {
	Dit        time.Duration
	Dah        time.Duration
	ElementGap time.Duration
	CharGap    time.Duration
	wordGap    time.Duration
}

// Mark returns the length of a dah when dah is true, and of a dit otherwise.
func (d Durations) Mark(dah bool) time.Duration {
	if dah {
		return d.Dah
	}
	return d.Dit
}

// ErrSpeed reports a Speed that Durations rejects.
var ErrSpeed = errors.New("timing: invalid speed")

// Durations returns the lengths for s. Elements and the gaps inside a
// character run at WPM. The character and word gaps follow the ARRL
// Farnsworth formula: with c = WPM and s = FWPM, a word adds
// ta = (60c - 37.2s) / (sc) seconds of gap time, split 3/19 per character gap
// and 7/19 per word gap. At s = c the gaps come out at 3 and 7 dits.
func (s Speed) Durations() (Durations, error) {
	if !(s.WPM > 0) || math.IsInf(s.WPM, 0) {
		return Durations{}, fmt.Errorf("%w: WPM %v, want a positive finite number", ErrSpeed, s.WPM)
	}
	fwpm := s.FWPM
	if fwpm == 0 {
		fwpm = s.WPM
	}
	if !(fwpm > 0) || fwpm > s.WPM {
		return Durations{}, fmt.Errorf("%w: FWPM %v, want greater than 0 and at most WPM %v", ErrSpeed, s.FWPM, s.WPM)
	}
	dit := parisDit / s.WPM
	ta := (60*s.WPM - 37.2*fwpm) / (fwpm * s.WPM)
	return Durations{
		Dit:        seconds(dit),
		Dah:        seconds(3 * dit),
		ElementGap: seconds(dit),
		CharGap:    seconds(3 * ta / 19),
		wordGap:    seconds(7 * ta / 19),
	}, nil
}

// parisDit is the dit in seconds at 1 WPM: the word PARIS and its word gap
// make 50 dits, sent once a minute.
const parisDit = 1.2

// WPM returns the speed whose dit lasts dit, the inverse of Durations.
func WPM(dit time.Duration) float64 { return parisDit / dit.Seconds() }

func seconds(s float64) time.Duration {
	return time.Duration(math.Round(s * float64(time.Second)))
}

// Span is a stretch of key-down (tone) or key-up (silence).
type Span struct {
	Down     bool
	Duration time.Duration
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

// Total returns the summed length of spans.
func Total(spans []Span) time.Duration {
	var total time.Duration
	for _, s := range spans {
		total += s.Duration
	}
	return total
}
