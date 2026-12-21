package content

import "github.com/sss7526/morse/internal/koch"

var letterOrder = usedOrder(Words)

// usedOrder returns the characters of koch.Order that src uses, in its order.
func usedOrder(src interface{ Uses(rune) bool }) string { return Usable(koch.Order, src.Uses) }

// level returns the characters a course over order has unlocked at level n.
func level(order string, n int) []rune { return []rune(order[:n]) }
