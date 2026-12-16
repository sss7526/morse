package content

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxCallsign is the longest callsign a learner can enter. It equals
// drill.MaxTyped, the longest answer a drill takes.
const MaxCallsign = 16

// ParseCallsign returns s with surrounding spaces removed and its letters in
// capitals, or an error when the result is not a callsign: empty, longer
// than MaxCallsign, holding a character other than a letter, a digit or /,
// missing a letter or a digit, or with a / first, last or beside another /.
func ParseCallsign(s string) (string, error) {
	call := strings.ToUpper(strings.TrimSpace(s))
	if call == "" {
		return "", errors.New("callsign is empty")
	}
	if n := utf8.RuneCountInString(call); n > MaxCallsign {
		return "", fmt.Errorf("%s has %d characters, at most %d fit", call, n, MaxCallsign)
	}
	var letter, digit bool
	for _, r := range call {
		switch {
		case isLetter(r):
			letter = true
		case isDigit(r):
			digit = true
		case r != '/':
			return "", fmt.Errorf("%s: %q is not a letter, a digit or /", call, string(r))
		}
	}
	if !digit {
		return "", fmt.Errorf("%s has no digit", call)
	}
	if !letter {
		return "", fmt.Errorf("%s has no letter", call)
	}
	if strings.HasPrefix(call, "/") || strings.HasSuffix(call, "/") || strings.Contains(call, "//") {
		return "", fmt.Errorf("%s: a / needs a letter or digit on each side", call)
	}
	return call, nil
}
