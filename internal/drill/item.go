package drill

import (
	"unicode/utf8"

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

// NextItem chooses the next item: introductions first, then an item of the
// session's material. A group is GroupLength characters drawn with the
// weights Next uses, with no character three times in a row across groups. A
// whole item comes from the material's source, holding a character drawn
// with the same weights, and differs from the item before it when the source
// can manage that in three draws. A My calls callsign first brings the
// introductions of its characters the learner has not met. NextItem returns
// false once the session is done. A session uses either Next and Answer or
// NextItem and AnswerItem.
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
	if s.pending != "" {
		s.item, s.pending = symbols(s.pending), ""
		return ItemPrompt{Symbols: s.item}, true
	}
	if s.src != nil {
		item := s.drawItem(s.src)
		if s.material == MyCalls {
			if fresh := s.unmet(item); len(fresh) > 0 {
				s.intros, s.pending = fresh, item
				return s.NextItem()
			}
		}
		s.item = symbols(item)
		return ItemPrompt{Symbols: s.item}, true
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

// drawItem draws a whole item from src. When the source spells nothing at
// the course's level, which only a progress file edited below the material's
// start level can cause, the item is the favored character alone.
func (s *Session) drawItem(src Source) string {
	chars := s.record.Course.Characters()
	var item string
	for range 3 {
		item = src.Draw(chars, s.favor(), s.rng)
		if item != s.lastItem {
			break
		}
	}
	if item == "" {
		item = string(s.favor())
	}
	s.lastItem = item
	return item
}

// unmet returns the characters of item, once each and in item order, that
// the session has not introduced and that neither its record nor the record
// passed to Know has answers for. It marks them met.
func (s *Session) unmet(item string) []rune {
	var out []rune
	for _, r := range item {
		if _, answered := s.record.Stats[string(r)]; answered || s.knows(r) || s.met[r] {
			continue
		}
		s.met[r] = true
		out = append(out, r)
	}
	return out
}

func symbols(text string) []code.Symbol {
	out := make([]code.Symbol, 0, len(text))
	for _, r := range text {
		out = append(out, symbol(r))
	}
	return out
}

// MaxTyped returns the most characters AnswerItem takes: GroupLength for
// groups, MaxTyped for a whole material.
func (s *Session) MaxTyped() int {
	if s.material.Whole() {
		return MaxTyped
	}
	return GroupLength
}

// AnswerItem scores typed as the answer to the current item. It aligns typed
// with the item and adds one result per sent character to that character's
// accuracy, right when Align sets it against the same character. A group
// counts each of those results toward the course; a whole item counts as one
// answer, right only when every pair matches. Item answers leave response
// times alone: a character typed during an item trails its sound by the
// learner's copy-behind delay. AnswerItem returns false, and changes nothing,
// when no item awaits an answer, typed holds more than MaxTyped characters,
// or a typed character has no Morse pattern.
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
	if len(answer) > s.MaxTyped() {
		return ItemResult{}, false
	}
	return s.answerRunes(answer), true
}

// Unreadable stands for a keyed pattern that no character has.
const Unreadable = utf8.RuneError

// KeyedText returns the character each keyed pattern stands for, or
// Unreadable.
func KeyedText(patterns []string) []rune {
	out := make([]rune, len(patterns))
	for i, p := range patterns {
		out[i] = Unreadable
		if sym, ok := code.Decode(p); ok {
			out[i] = []rune(sym.Text)[0]
		}
	}
	return out
}

// AnswerKeyed scores keyed patterns as the answer to the current item, as
// AnswerItem scores typed text, with no limit on their number. An unreadable
// pattern counts against the character it lines up with. AnswerKeyed returns
// false, and changes nothing, when no item awaits an answer.
func (s *Session) AnswerKeyed(patterns []string) (ItemResult, bool) {
	if s.item == nil {
		return ItemResult{}, false
	}
	return s.answerRunes(KeyedText(patterns)), true
}

func (s *Session) answerRunes(answer []rune) ItemResult {
	sent := make([]rune, len(s.item))
	for i, sym := range s.item {
		sent[i] = []rune(sym.Text)[0]
	}

	whole := s.material.Whole()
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
		if !whole {
			if res.Unlocked = s.count(res.Correct); res.Unlocked != 0 {
				g.Unlocked = append(g.Unlocked, res.Unlocked)
			}
		}
		s.results = append(s.results, res)
		g.Results = append(g.Results, res)
	}
	if whole {
		if r := s.count(g.Full()); r != 0 {
			g.Unlocked = append(g.Unlocked, r)
		}
	}
	s.items++
	if g.Full() {
		s.fullItems++
	}
	s.item = nil
	return g
}
