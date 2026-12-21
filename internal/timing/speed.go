package timing

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrSpeed reports a Speed that Durations rejects.
var ErrSpeed = errors.New("timing: invalid speed")

// parisDit is the dit in seconds at 1 WPM: the word PARIS and its word gap
// make 50 dits, sent once a minute.
const parisDit = 1.2

// The standard lengths of a dah and of the gaps between characters and
// between words, in dits. The gap inside a character lasts 1 dit, as a dit
// does.
const (
	DahDits     = 3
	CharGapDits = 3
	wordGapDits = 7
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
		Dah:        seconds(DahDits * dit),
		ElementGap: seconds(dit),
		charGap:    seconds(CharGapDits * ta / 19),
		wordGap:    seconds(wordGapDits * ta / 19),
	}, nil
}

// Durations holds the element and gap lengths for one Speed.
type Durations struct {
	Dit        time.Duration
	Dah        time.Duration
	ElementGap time.Duration
	charGap    time.Duration
	wordGap    time.Duration
}

// Mark returns the length of a dah when dah is true, and of a dit otherwise.
func (d Durations) Mark(dah bool) time.Duration {
	if dah {
		return d.Dah
	}
	return d.Dit
}

// WPM returns the speed whose dit lasts dit, the inverse of Durations.
func WPM(dit time.Duration) float64 { return parisDit / dit.Seconds() }

func seconds(s float64) time.Duration {
	return time.Duration(math.Round(s * float64(time.Second)))
}
