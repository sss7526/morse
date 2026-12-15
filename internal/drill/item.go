package drill

import (
	"fmt"
	"strings"

	"github.com/sss7526/morse/internal/code"
)

// GroupLength is the number of characters in a group.
const GroupLength = 5

// ItemPrompt is one item to play, or one new character to introduce.
type ItemPrompt struct {
	Symbols []code.Symbol
	// Intro marks a new character, alone in Symbols, to play without asking
	// for an answer.
	Intro bool
}

// ItemResult is one scored item.
type ItemResult struct {
	// Pairs aligns the typed answer with the item, in order.
	Pairs []Pair
	// Results holds one result per sent character, in item order.
	Results []Result
	// Unlocked holds the characters the item's answers unlocked.
	Unlocked []rune
}

// Full reports whether the answer copied the item without an error.
func (g ItemResult) Full() bool {
	for _, p := range g.Pairs {
		if !p.Match() {
			return false
		}
	}
	return true
}

// Correct counts the sent characters copied right.
func (g ItemResult) Correct() int {
	n := 0
	for _, r := range g.Results {
		if r.Correct {
			n++
		}
	}
	return n
}

// NextItem chooses the next item: introductions first, then a group of
// GroupLength characters drawn with the weights Next uses, with no character
// three times in a row across groups. It returns false once the session is
// done. A session uses either Next and Answer or NextItem and AnswerItem.
func (s *Session) NextItem() (ItemPrompt, bool) {
	s.item = nil
	if s.Done() {
		return ItemPrompt{}, false
	}
	if len(s.intros) > 0 {
		r := s.intros[0]
		s.intros = s.intros[1:]
		return ItemPrompt{Symbols: []code.Symbol{symbol(r)}, Intro: true}, true
	}
	group := make([]code.Symbol, GroupLength)
	for i := range group {
		r := s.pick()
		s.remember(r)
		group[i] = symbol(r)
	}
	s.item = group
	return ItemPrompt{Symbols: group}, true
}

// AnswerItem scores typed as the answer to the current item. It aligns
// typed with the group and records one answer per sent character, right when
// Align sets it against the same character. Group answers update accuracy
// and leave response times alone: a character typed during a group trails
// its sound by the learner's copy-behind delay. AnswerItem returns false,
// and changes nothing, when no item awaits an answer, typed holds more
// characters than the group, or a typed character has no Morse pattern.
func (s *Session) AnswerItem(typed string) (ItemResult, bool) {
	if s.item == nil {
		return ItemResult{}, false
	}
	var answer []rune
	for _, r := range typed {
		sym, ok := code.Character(r)
		if !ok {
			return ItemResult{}, false
		}
		answer = append(answer, []rune(sym.Text)[0])
	}
	if len(answer) > len(s.item) {
		return ItemResult{}, false
	}
	sent := make([]rune, len(s.item))
	for i, sym := range s.item {
		sent[i] = []rune(sym.Text)[0]
	}

	g := ItemResult{Pairs: Align(sent, answer)}
	for _, p := range g.Pairs {
		if p.Sent == 0 {
			continue
		}
		res := Result{Prompt: symbol(p.Sent), Correct: p.Match()}
		if p.Typed != 0 {
			res.Answer = symbol(p.Typed)
		}
		s.stats(res.Prompt.Text).addResult(res.Correct)
		if res.Unlocked = s.count(res.Correct); res.Unlocked != 0 {
			g.Unlocked = append(g.Unlocked, res.Unlocked)
		}
		s.results = append(s.results, res)
		g.Results = append(g.Results, res)
	}
	s.items++
	if g.Full() {
		s.fullItems++
	}
	s.item = nil
	return g, true
}

// Material is what a drill plays or shows.
type Material string

const (
	// Characters presents one character at a time.
	Characters Material = "characters"
	// Groups presents GroupLength characters at a time.
	Groups Material = "groups"
)

// ParseMaterial returns the material named name.
func ParseMaterial(name string) (Material, error) {
	switch m := Material(name); m {
	case Characters, Groups:
		return m, nil
	}
	return "", fmt.Errorf("drill: unknown material %q, want characters or groups", name)
}

// Label returns the material's display name.
func (m Material) Label() string {
	return strings.ToUpper(string(m[:1])) + string(m[1:])
}
