package keyer

import (
	"strings"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

// replayLimit is the most elements a replay sends, more than any character
// has, since a paddle never let go would send for ever.
const replayLimit = 10

// Press is a paddle press or release at At, counted from the start of the
// character's first element.
type Press struct {
	At      time.Duration
	Element Element
	Down    bool
}

// Replay returns the pattern an iambic keyer of kind sends at the speed of d
// for presses, in order of At, when it chooses each element the moment the last
// one's space ends. The first element starts at 0, or at the first press after
// it. Any other kind sends nothing.
func Replay(kind Kind, d timing.Durations, presses []Press) string {
	if kind != IambicA && kind != IambicB {
		return ""
	}
	k := &iambic{sender: newSender(d), modeB: kind == IambicB}
	var sent strings.Builder
	at := time.Duration(0)
	for sent.Len() < replayLimit {
		for len(presses) > 0 && presses[0].At <= at {
			k.apply(presses[0])
			presses = presses[1:]
		}
		mark, space, ok := k.Next()
		switch {
		case ok:
			sent.WriteByte(byte(k.current))
			at += mark + space
		case len(presses) == 0:
			return sent.String()
		default:
			at = presses[0].At
		}
	}
	return sent.String()
}

func (k *iambic) apply(p Press) {
	if p.Down {
		k.Press(p.Element)
	} else {
		k.Release(p.Element)
	}
}
