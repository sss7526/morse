package content

import "github.com/sss7526/morse/internal/koch"

var letterOrder = usedOrder(Words)

// usedOrder returns the characters of koch.Order that src uses, in its order.
func usedOrder(src interface{ Uses(rune) bool }) string { return Usable(koch.Order, src.Uses) }
