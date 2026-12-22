package drill

import (
	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
)

// groupLength is the number of characters in a group.
const groupLength = 5

// maxWholeTyped is the longest answer a whole material takes: the longest
// callsign a learner can enter. Every word in the list is shorter, so a word
// answer has room for one more character.
const maxWholeTyped = content.MaxCallsign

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
func (r ItemResult) Full() bool {
	for _, p := range r.Pairs {
		if !p.Match() {
			return false
		}
	}
	return true
}

// Correct counts the sent characters copied right.
func (r ItemResult) Correct() int {
	n := 0
	for _, res := range r.Results {
		if res.Correct {
			n++
		}
	}
	return n
}

// MaxTyped returns the most characters AnswerItem takes: groupLength for
// groups, maxWholeTyped for a whole material.
func (s *Session) MaxTyped() int {
	if s.material.Whole() {
		return maxWholeTyped
	}
	return groupLength
}

// AnswerItem scores typed as the answer to the current item. It aligns typed
// with the item and adds one result per sent character to that character's
// accuracy, right when align sets it against the same character. A group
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
		answer = append(answer, sym.Rune())
	}
	if len(answer) > s.MaxTyped() {
		return ItemResult{}, false
	}
	return s.answerRunes(answer), true
}

// AnswerKeyed scores keyed patterns as the answer to the current item, as
// AnswerItem scores typed text, with no limit on their number. An unreadable
// pattern counts against the character it lines up with. AnswerKeyed returns
// false, and changes nothing, when no item awaits an answer.
func (s *Session) AnswerKeyed(patterns []string) (ItemResult, bool) {
	if s.item == nil {
		return ItemResult{}, false
	}
	return s.answerRunes(code.Spell(patterns)), true
}

// nextItem chooses the next item of a Sequence material as Next describes,
// with its meaning from the material, or the first introduction a My calls
// callsign brings.
func (s *Session) nextItem() Prompt {
	switch {
	case s.pending != "":
		s.item, s.pending = symbols(s.pending), ""
	case s.src != nil:
		item := s.drawItem(s.src)
		if s.material == MyCalls {
			if fresh := s.unmet(item); len(fresh) > 0 {
				s.intros, s.pending = fresh, item
				return s.intro()
			}
		}
		s.item = symbols(item)
	default:
		s.item = make(code.Word, groupLength)
		for i := range s.item {
			r := s.pick()
			s.remember(r)
			s.item[i] = symbol(r)
		}
	}
	return Prompt{Word: s.item, Meaning: s.material.meaning(s.item.Text())}
}

// drawItem draws a whole item from src. When the source spells nothing at
// the course's level, which only a progress file edited below the material's
// start level can cause, the item is the favored character alone.
func (s *Session) drawItem(src itemSource) string {
	chars := s.record.Standing.Characters()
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

func (s *Session) answerRunes(answer []rune) ItemResult {
	sent := s.item.Runes()

	whole := s.material.Whole()
	scored := ItemResult{Pairs: align(sent, answer)}
	for _, p := range scored.Pairs {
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
				scored.Unlocked = append(scored.Unlocked, res.Unlocked)
			}
		}
		s.results = append(s.results, res)
		scored.Results = append(scored.Results, res)
	}
	if whole {
		if r := s.count(scored.Full()); r != 0 {
			scored.Unlocked = append(scored.Unlocked, r)
		}
	}
	s.items++
	if scored.Full() {
		s.fullItems++
	}
	s.item = nil
	return scored
}

func symbols(text string) code.Word {
	out := make(code.Word, 0, len(text))
	for _, r := range text {
		out = append(out, symbol(r))
	}
	return out
}
