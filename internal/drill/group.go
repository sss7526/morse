package drill

import (
	"fmt"
	"strings"

	"github.com/sss7526/morse/internal/code"
)

// GroupLength is the number of characters in a group.
const GroupLength = 5

// GroupPrompt is one group to play, or one new character to introduce.
type GroupPrompt struct {
	Symbols []code.Symbol
	// Intro marks a new character, alone in Symbols, to play without asking
	// for an answer.
	Intro bool
}

// GroupResult is one scored group.
type GroupResult struct {
	// Pairs aligns the typed answer with the group, in order.
	Pairs []Pair
	// Results holds one answer per sent character, in group order.
	Results []Result
}

// Full reports whether the answer copied the group without an error.
func (g GroupResult) Full() bool {
	for _, p := range g.Pairs {
		if !p.Match() {
			return false
		}
	}
	return true
}

// Correct counts the sent characters copied right.
func (g GroupResult) Correct() int {
	n := 0
	for _, r := range g.Results {
		if r.Correct {
			n++
		}
	}
	return n
}

// NextGroup chooses the next group: introductions first, then GroupLength
// characters drawn with the weights Next uses, with no character three times
// in a row across groups. It returns false once the session is done. A
// session uses either Next and Answer or NextGroup and AnswerGroup.
func (s *Session) NextGroup() (GroupPrompt, bool) {
	s.group = nil
	if s.Done() {
		return GroupPrompt{}, false
	}
	if len(s.intros) > 0 {
		r := s.intros[0]
		s.intros = s.intros[1:]
		return GroupPrompt{Symbols: []code.Symbol{symbol(r)}, Intro: true}, true
	}
	group := make([]code.Symbol, GroupLength)
	for i := range group {
		r := s.pick()
		s.remember(r)
		group[i] = symbol(r)
	}
	s.group = group
	return GroupPrompt{Symbols: group}, true
}

// AnswerGroup scores typed as the answer to the current group. It aligns
// typed with the group and records one answer per sent character, right when
// Align sets it against the same character. Group answers update accuracy
// and leave response times alone: a character typed during a group trails
// its sound by the learner's copy-behind delay. AnswerGroup returns false,
// and changes nothing, when no group awaits an answer, typed holds more
// characters than the group, or a typed character has no Morse pattern.
func (s *Session) AnswerGroup(typed string) (GroupResult, bool) {
	if s.group == nil {
		return GroupResult{}, false
	}
	var answer []rune
	for _, r := range typed {
		sym, ok := code.Character(r)
		if !ok {
			return GroupResult{}, false
		}
		answer = append(answer, []rune(sym.Text)[0])
	}
	if len(answer) > len(s.group) {
		return GroupResult{}, false
	}
	sent := make([]rune, len(s.group))
	for i, sym := range s.group {
		sent[i] = []rune(sym.Text)[0]
	}

	g := GroupResult{Pairs: Align(sent, answer)}
	for _, p := range g.Pairs {
		if p.Sent == 0 {
			continue
		}
		res := Result{Prompt: symbol(p.Sent), Correct: p.Match()}
		if p.Typed != 0 {
			res.Answer = symbol(p.Typed)
		}
		s.stats(res.Prompt.Text).addResult(res.Correct)
		if s.record.Course.Record(res.Correct) {
			res.Unlocked = s.record.Course.Newest()
			s.intros = append(s.intros, res.Unlocked)
		}
		s.results = append(s.results, res)
		g.Results = append(g.Results, res)
	}
	s.groups++
	if g.Full() {
		s.fullGroups++
	}
	s.group = nil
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
