package content

import (
	"regexp"
	"slices"

	"github.com/sss7526/morse/internal/koch"
)

var letterOrder = Words.Order(koch.Order)

var callsignFormat = regexp.MustCompile(`^([A-Z]{1,2})([0-9])([A-Z]{1,3})(/[PM])?$`)

// usedOrder returns the characters of koch.Order that src uses, in its order.
func usedOrder(src interface{ Uses(rune) bool }) string { return Usable(koch.Order, src.Uses) }

// level returns the characters a course over order has unlocked at level n.
func level(order string, n int) []rune { return []rune(order[:n]) }

func uniq(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}
