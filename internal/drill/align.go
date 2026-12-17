package drill

// Pair is one column of an alignment: a sent character and the typed
// character set against it. A zero Sent marks an extra typed character, and
// a zero Typed marks a missed one.
type Pair struct {
	Sent  rune
	Typed rune
}

// Match reports whether the typed character is the sent one.
func (p Pair) Match() bool { return p.Sent != 0 && p.Sent == p.Typed }

// alignCost orders alignments: fewer edits first, then more matches.
type alignCost struct {
	edits   int
	matches int
}

func (a alignCost) less(b alignCost) bool {
	return a.edits < b.edits || a.edits == b.edits && a.matches > b.matches
}

// align lines typed up with sent by edit distance, with a cost of one for a
// wrong, a missed and an extra character. Among the alignments with the
// fewest edits it returns one with the most matches, so a character typed
// out of place counts as missed in one place and extra in the other, and the
// characters around it still match. Ties go to a wrong character over a
// missed one, and to a missed one over an extra one.
func align(sent, typed []rune) []Pair {
	// best[i][j] is the cost of aligning sent[i:] with typed[j:].
	best := make([][]alignCost, len(sent)+1)
	for i := range best {
		best[i] = make([]alignCost, len(typed)+1)
	}
	for i := len(sent); i >= 0; i-- {
		for j := len(typed); j >= 0; j-- {
			if i == len(sent) && j == len(typed) {
				continue
			}
			var c alignCost
			first := true
			for _, step := range alignSteps(sent, typed, i, j, best) {
				if first || step.cost.less(c) {
					c, first = step.cost, false
				}
			}
			best[i][j] = c
		}
	}

	pairs := make([]Pair, 0, max(len(sent), len(typed)))
	i, j := 0, 0
	for i < len(sent) || j < len(typed) {
		for _, step := range alignSteps(sent, typed, i, j, best) {
			if step.cost == best[i][j] {
				pairs = append(pairs, step.pair)
				i, j = step.i, step.j
				break
			}
		}
	}
	return pairs
}

type alignStep struct {
	pair Pair
	i, j int
	cost alignCost
}

// alignSteps returns the moves from (i, j) in tie-break order, each with the
// cost of the alignment it leads to.
func alignSteps(sent, typed []rune, i, j int, best [][]alignCost) []alignStep {
	var steps []alignStep
	if i < len(sent) && j < len(typed) {
		c := best[i+1][j+1]
		if sent[i] == typed[j] {
			c.matches++
		} else {
			c.edits++
		}
		steps = append(steps, alignStep{Pair{sent[i], typed[j]}, i + 1, j + 1, c})
	}
	if i < len(sent) {
		c := best[i+1][j]
		c.edits++
		steps = append(steps, alignStep{Pair{Sent: sent[i]}, i + 1, j, c})
	}
	if j < len(typed) {
		c := best[i][j+1]
		c.edits++
		steps = append(steps, alignStep{Pair{Typed: typed[j]}, i, j + 1, c})
	}
	return steps
}
