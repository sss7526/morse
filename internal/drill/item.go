package drill

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
)

// groupLength is the number of characters in a group.
const groupLength = 5

// maxWholeTyped is the longest answer a whole material takes: the longest
// callsign a learner can enter. Every word in the list is shorter, so a word
// answer has room for one more character.
const maxWholeTyped = content.MaxCallsign

// maxPhraseTyped is the longest answer Phrases takes, spaces included. It
// leaves the widest phrase, 32 columns, room for eight more characters.
const maxPhraseTyped = 40

// ItemResult is one scored item.
type ItemResult struct {
	// Pairs aligns the typed answer with the item, in order.
	Pairs []Pair
	// Words reports whether each word sent was copied right, in order. It is
	// nil for a group, whose characters count one by one.
	Words []bool
	// Unlocked holds the character the item unlocked, or zero.
	Unlocked rune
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

// Score counts the answers a group's result holds, one for each character sent
// and each surplus one, and those among them that are right.
func (r ItemResult) Score() (right, answers int) {
	for _, p := range r.Pairs {
		if p.Sent != 0 {
			answers++
		}
		if p.Match() {
			right++
		}
	}
	return right, answers + r.surplus()
}

// surplus returns how many more characters the answer holds than the item. An
// extra character beside a missed one is not among them: the missed one already
// counts as wrong.
func (r ItemResult) surplus() int {
	n := 0
	for _, p := range r.Pairs {
		if p.Typed != 0 {
			n++
		}
		if p.Sent != 0 {
			n--
		}
	}
	return max(0, n)
}

// MaxTyped returns the most characters AnswerItem takes: groupLength for
// groups, maxPhraseTyped for Phrases, and maxWholeTyped for any other whole
// material.
func (s *Session) MaxTyped() int {
	if s.course.Material == Phrases {
		return maxPhraseTyped
	}
	if s.course.Material.Whole() {
		return maxWholeTyped
	}
	return groupLength
}

// AnswerItem scores typed as the answer to the current item. It aligns typed
// with the item and adds one result per sent character to that character's
// accuracy, right when align sets it against the same character. A group
// counts each of those results toward the course, and a wrong answer for each
// surplus character, which only a keyed answer can hold; a whole item counts each of
// its words, as wordResults scores them. A typed character reads as decode
// reads its pattern, and a typed word that names a prosign of the course as
// readTyped says. The spaces between typed words score nothing. Item answers
// leave response times alone: a character typed during an item trails its
// sound by the learner's copy-behind delay. AnswerItem returns false, and
// changes nothing, when no item awaits an answer, typed holds more than
// MaxTyped characters, or a typed character has no Morse pattern.
func (s *Session) AnswerItem(typed string) (ItemResult, bool) {
	if s.item == nil {
		return ItemResult{}, false
	}
	if utf8.RuneCountInString(typed) > s.MaxTyped() {
		return ItemResult{}, false
	}
	answer, ok := s.readTyped(typed)
	if !ok {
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
	return s.answerRunes(s.KeyedText(patterns)), true
}

// KeyedText returns the character each keyed pattern reads as in the course,
// as decode reads it, or code.Unreadable for a pattern no character has.
func (s *Session) KeyedText(patterns []string) []rune {
	out := make([]rune, len(patterns))
	for i, p := range patterns {
		out[i] = code.Unreadable
		if sym := s.decode(p); sym.Text != "" {
			out[i] = sym.Rune()
		}
	}
	return out
}

// nextItem chooses the next item of a Sequence material as Next describes,
// or the first introduction a My calls callsign brings.
func (s *Session) nextItem() Prompt {
	var item content.Item
	switch {
	case s.pending != content.Item{}:
		item, s.pending = s.pending, content.Item{}
		s.item = words(item.Text)
	case s.src != nil:
		item = s.drawItem(s.src)
		if s.course.Material == MyCalls {
			if fresh := s.unmet(item.Text); len(fresh) > 0 {
				s.intros, s.pending = fresh, item
				return s.intro()
			}
		}
		s.item = words(item.Text)
	default:
		group := make(code.Word, groupLength)
		for i := range group {
			r := s.pick()
			s.remember(r)
			group[i] = symbol(r)
		}
		s.item = []code.Word{group}
	}
	return Prompt{Words: s.item, Meaning: item.Meaning}
}

// drawItem draws a whole item from src. When the source spells nothing at
// the course's level, which only a level below the material's start
// can cause, the item is the favored character alone.
func (s *Session) drawItem(src itemSource) content.Item {
	chars := s.record.Standing.Characters()
	var item content.Item
	for range 3 {
		item = src.Draw(chars, s.pick(), s.rng)
		if item != s.lastItem {
			break
		}
	}
	if item.Text == "" {
		item.Text = string(s.pick())
	}
	s.lastItem = item
	return item
}

// unmet returns the characters of item, once each and in item order, that
// the session has not introduced and that neither its record nor the records
// passed to Know have answers for. It marks them met.
func (s *Session) unmet(item string) []rune {
	var out []rune
	for _, r := range item {
		if s.knows(r) || s.met[r] {
			continue
		}
		s.met[r] = true
		out = append(out, r)
	}
	return out
}

// readTyped returns the characters typed reads as, or false when one has no
// Morse pattern. A word that names a prosign of the course, such as AR, reads
// as the prosign, or as its letters when those match the item with fewer
// mistakes: AR may be the prosign, or two letters of CARL.
func (s *Session) readTyped(typed string) ([]rune, bool) {
	var words [][]rune
	letters := map[int][]rune{}
	for w := range strings.FieldsSeq(typed) {
		var word []rune
		for _, r := range w {
			sym, ok := code.Character(r)
			if !ok {
				return nil, false
			}
			word = append(word, s.decode(sym.Pattern).Rune())
		}
		if sym, ok := code.Prosign(w); ok && strings.ContainsRune(s.record.Standing.Order, sym.Rune()) {
			letters[len(words)] = word
			word = []rune{sym.Rune()}
		}
		words = append(words, word)
	}
	sent := slices.Concat(s.item...).Runes()
	for i := range words {
		spelled, ok := letters[i]
		if !ok {
			continue
		}
		fewest, prosign := mistakes(sent, slices.Concat(words...)), words[i]
		words[i] = spelled
		if mistakes(sent, slices.Concat(words...)) >= fewest {
			words[i] = prosign
		}
	}
	return slices.Concat(words...), true
}

func (s *Session) answerRunes(answer []rune) ItemResult {
	texts := make([]string, len(s.item))
	for i, w := range s.item {
		texts[i] = w.Text()
	}
	s.begin(strings.Join(texts, " "), string(answer))

	whole := s.course.Material.Whole()
	scored := ItemResult{Pairs: align(slices.Concat(s.item...).Runes(), answer)}
	for _, p := range scored.Pairs {
		if p.Sent == 0 {
			continue
		}
		sent := Sent{Char: p.Sent, Correct: p.Match()}
		if !p.Match() {
			sent.Mistaken = p.Typed
		}
		s.add(sent)
		if !whole {
			s.count(p.Match())
		}
	}
	if whole {
		scored.Words = wordResults(scored.Pairs, s.item)
		for _, right := range scored.Words {
			s.count(right)
		}
	} else {
		for range scored.surplus() {
			s.count(false)
		}
	}
	scored.Unlocked = s.unlock()
	s.items++
	if scored.Full() {
		s.fullItems++
	}
	s.item = nil
	return scored
}

// PairWords returns, for each of pairs, the index of the word of sent it
// belongs to. An extra character belongs to the word before it, or to the
// first when none comes before.
func PairWords(pairs []Pair, sent []code.Word) []int {
	out := make([]int, len(pairs))
	word, left := 0, len(sent[0])
	for i, p := range pairs {
		if p.Sent != 0 {
			if left == 0 {
				word++
				left = len(sent[word])
			}
			left--
		}
		out[i] = word
	}
	return out
}

// mistakes counts the pairs that do not match when answer aligns with sent.
func mistakes(sent, answer []rune) int {
	n := 0
	for _, p := range align(sent, answer) {
		if !p.Match() {
			n++
		}
	}
	return n
}

// wordResults reports whether pairs copy each word of sent right: each pair
// PairWords puts in the word matches.
func wordResults(pairs []Pair, sent []code.Word) []bool {
	right := make([]bool, len(sent))
	for i := range right {
		right[i] = true
	}
	for i, word := range PairWords(pairs, sent) {
		if !pairs[i].Match() {
			right[word] = false
		}
	}
	return right
}

// words returns the words of text, which single spaces separate.
func words(text string) []code.Word {
	var out []code.Word
	for w := range strings.FieldsSeq(text) {
		word := make(code.Word, 0, len(w))
		for _, r := range w {
			word = append(word, symbol(r))
		}
		out = append(out, word)
	}
	return out
}
