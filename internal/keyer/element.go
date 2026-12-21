package keyer

import "github.com/sss7526/morse/internal/code"

// Element is one Morse element, written as in code patterns.
type Element byte

const (
	Dit Element = code.Dit
	Dah Element = code.Dah
)

func (e Element) other() Element {
	if e == Dit {
		return Dah
	}
	return Dit
}

func (e Element) index() int {
	if e == Dah {
		return 1
	}
	return 0
}
