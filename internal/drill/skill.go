package drill

import (
	"fmt"
	"strings"

	"github.com/sss7526/morse/internal/enum"
)

// Kinds lists the modes in menu order.
var Kinds = []Kind{Listen, Read, Flash, Send}

// Kind is a training mode.
type Kind string

const (
	// Listen plays a character and asks for its key.
	Listen Kind = "listen"
	// Read shows a character's code and asks for its key.
	Read Kind = "read"
	// Flash blinks a character's code as light and asks for its key.
	Flash Kind = "flash"
	// Send shows a character and asks for its code on a key or paddle.
	Send Kind = "send"
)

// Label returns the mode's display name.
func (k Kind) Label() string {
	return strings.ToUpper(string(k[:1])) + string(k[1:])
}

// ParseKind returns the mode named name.
func ParseKind(name string) (Kind, error) {
	k, err := enum.Parse("mode", name, Kinds)
	if err != nil {
		return "", fmt.Errorf("drill: %w", err)
	}
	return k, nil
}
