// Package koch holds the Koch method: the orders its courses introduce
// characters in, and a course's standing, with the rule that unlocks its
// next character.
package koch

import "github.com/sss7526/morse/internal/code"

// Order is the character course's order. Lesson 1 teaches the first two
// characters, and each later lesson adds one.
const Order = "KMURESNAPTLWI.JZ=FOY,VG5/Q92H38B?47C1D60X"

// Prosigns is the course order of the prosigns: those of an ordinary
// contact first, by how often operators send them, then the rest.
const Prosigns = string(code.AR) + string(code.SK) + string(code.KN) + string(code.BT) +
	string(code.BK) + string(code.AS) + string(code.SN) + string(code.CL) + string(code.HH) +
	string(code.CT) + string(code.SOS)
