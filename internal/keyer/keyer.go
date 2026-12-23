// Package keyer turns key and paddle presses into Morse elements and decodes
// keyed timing into characters.
//
// A paddle keyer (iambic or tapPaddle) sends elements at a set speed. The
// audio synthesizer calls its Next method on the synthesizer's sample clock,
// so element lengths stay exact whatever the timing of the key events. A
// straight key has no keyer: the key itself sounds the sidetone, and a
// decoder reads its timing. A Keying runs a Send session's keying on either,
// and learns the learner's dit and rhythm into a Profile. It also reads running
// text with no prompt, by the standard proportions, and learns nothing from it.
package keyer

import (
	"fmt"

	"github.com/sss7526/morse/internal/enum"
)

// Kinds lists every kind in menu order.
var Kinds = []Kind{Straight, IambicA, IambicB, Tap}

// Kind is a way of keying.
type Kind string

const (
	Straight Kind = "straight"
	IambicA  Kind = "iambic-a"
	IambicB  Kind = "iambic-b"
	Tap      Kind = "tap"
)

// Label returns the kind's display name.
func (k Kind) Label() string {
	switch k {
	case Straight:
		return "straight key"
	case IambicA:
		return "iambic A"
	case IambicB:
		return "iambic B"
	case Tap:
		return "tap paddle"
	}
	return string(k)
}

// NeedsReleases reports whether the kind needs key release events: a straight
// key times each press, and an iambic keyer keeps sending while a paddle is
// held.
func (k Kind) NeedsReleases() bool {
	return k != Tap
}

// ParseKind returns the kind named s.
func ParseKind(s string) (Kind, error) {
	k, err := enum.Parse("keyer", s, Kinds)
	if err != nil {
		return "", fmt.Errorf("keyer: %w", err)
	}
	return k, nil
}
