// Package drill runs Koch character drills: it chooses prompts, scores
// answers, times responses, and records progress. It takes every timestamp
// as an argument and never reads the clock.
package drill

import (
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

// Prompt is what a session presents next: one character in a session of
// Characters or Prosigns, an item of any other material, or a new character
// to introduce.
type Prompt struct {
	Words []code.Word
	// Intro marks a new character, alone in Words, to show and play without
	// asking for an answer.
	Intro bool
	// Meaning holds what the prompt stands for, or "": a prosign's or ='s
	// meaning for a character, a Q-code's, an abbreviation's or a phrase's for
	// an item.
	Meaning string
}

// Word returns every character of the prompt in order, as one word.
func (p Prompt) Word() code.Word { return slices.Concat(p.Words...) }

// Result is one scored answer to a character asked alone.
type Result struct {
	Prompt  code.Symbol
	Answer  code.Symbol
	Correct bool
	// Response runs from the time passed to Expect to the answer. It is
	// negative for an answer given before the prompt finished.
	Response time.Duration
	// Unlocked holds the character this answer unlocked, or zero.
	Unlocked rune
}

// Answered is one scored prompt and what it added to the course's record.
type Answered struct {
	// Level is the course's level when the prompt was drawn, and Next its
	// level once the answer was scored.
	Level, Next int
	// Sent and Text are the prompt and the answer as code.Transcribe writes
	// them.
	Sent, Text string
	// Answers holds what the prompt added to Standing.Recent, oldest first.
	Answers []bool
	// Results holds what it added to Record.Stats, in the order sent.
	Results []Sent
}

// Sent is one character sent and the result of its answer.
type Sent struct {
	Char rune
	CharResult
	// Mistaken is the character answered in Char's place: 0 for a right
	// answer and for a missed character, and code.Unreadable for an answer
	// that is no character.
	Mistaken rune
}

// Session is one run of prompts in a course.
type Session struct {
	course  Course
	record  *Record
	rng     *rand.Rand
	length  int
	results []Sent // every character sent, in order
	intros  []rune
	last    []rune
	asked   map[rune]bool // the characters among results

	// current is the character awaiting an answer while waiting is set. Its
	// response time runs from end, which Expect sets.
	current code.Symbol
	end     time.Time
	waiting bool

	// scored describes the last answer.
	scored Answered

	// known holds other records whose characters need no introduction.
	known []*Record

	// untimed has the answers record no response times.
	untimed bool

	// answered counts the answers toward the course, right those answered
	// right, and late the prompts that Miss ended.
	answered int
	right    int
	late     int
	// unlocks holds the characters the session unlocked, in order.
	unlocks []rune

	// item is the item awaiting an answer, or nil, and lastItem the last item
	// a whole material drew.
	item      []code.Word
	lastItem  content.Item
	items     int
	fullItems int

	// src draws the items of a whole material, or is nil.
	src itemSource
	// pending is the callsign a My calls session plays once the
	// introductions its characters brought have run, and met holds the
	// characters the session has introduced.
	pending content.Item
	met     map[rune]bool
}

// NewSession starts a session of length answers in course c. The session first
// introduces the characters the record has no answers for.
func NewSession(c Course, record *Record, length int, rng *rand.Rand) *Session {
	s := &Session{course: c, record: record, rng: rng, length: length, asked: map[rune]bool{}, src: c.Material.source()}
	for _, r := range record.Standing.Characters() {
		if _, seen := record.Stats[r]; !seen {
			s.intros = append(s.intros, r)
		}
	}
	return s
}

// Know skips the introduction of every character that one of others has
// answers for, now and when the course unlocks it: the learner met those
// characters in another course of the same skill. A nil record, which a
// course never started has, knows none.
func (s *Session) Know(others ...*Record) {
	s.known = others
	s.intros = slices.DeleteFunc(s.intros, s.knows)
}

// Untimed has the session record no response times: the learner hears each
// prompt in speech, whose length the session cannot know.
func (s *Session) Untimed() { s.untimed = true }

// Standing returns the course's standing now.
func (s *Session) Standing() koch.Standing { return s.record.Standing }

// Score returns the answers toward the course so far, and how many were
// right.
func (s *Session) Score() (right, answered int) { return s.right, s.answered }

// Answered returns the last prompt answered, or the zero value before the
// first answer.
func (s *Session) Answered() Answered { return s.scored }

// Length returns the number of answers the session asks for.
func (s *Session) Length() int { return s.length }

// Next chooses the next prompt, or returns false once the session is done.
// Introductions come first. After them a session of Characters or Prosigns
// asks for one unlocked character, drawn with a weight from its stats. A
// session of Groups asks for groupLength characters drawn with the same
// weights, with no character three times in a row across groups. A session
// of a whole material asks for an item from the material's source, holding a
// character drawn with the same weights, that differs from the item before
// it when the source can manage that in three draws. A My calls callsign
// first brings the introductions of its characters the learner has not met.
//
// A session of Characters or Prosigns takes its answers through Answer,
// AnswerName and AnswerPattern, and a session of any other material through
// AnswerItem and AnswerKeyed.
func (s *Session) Next() (Prompt, bool) {
	s.waiting, s.item = false, nil
	switch {
	case s.done():
		return Prompt{}, false
	case len(s.intros) > 0:
		return s.intro(), true
	case s.course.Material.Sequence():
		return s.nextItem(), true
	}
	s.current, s.end, s.waiting = symbol(s.pick()), time.Time{}, true
	return Prompt{Words: []code.Word{{s.current}}, Meaning: code.Meaning(s.current.Text)}, true
}

// Expect sets when the current prompt finishes presenting. Callers set it
// once when they start the prompt, from its expected length, and may set it
// again when it really finishes.
func (s *Session) Expect(end time.Time) { s.end = end }

// Answer scores text, one character, as the answer to the current prompt.
// An answer with the prompt's pattern is right, so + answers AR. It returns
// false, and changes nothing, when no prompt awaits an answer or text is not
// a single character with a Morse pattern.
func (s *Session) Answer(text string, now time.Time) (Result, bool) {
	if !s.waiting || utf8.RuneCountInString(text) != 1 {
		return Result{}, false
	}
	r, _ := utf8.DecodeRuneInString(text)
	answer, ok := code.Character(r)
	if !ok {
		return Result{}, false
	}
	return s.score(answer, now), true
}

// AnswerName scores letters typed as a prosign's name, such as AR, as the
// answer to the current prompt. Letters that name no prosign score wrong, as
// an answer with no pattern. It returns false, and changes nothing, when no
// prompt awaits an answer, letters is empty, or a letter has no Morse
// pattern.
func (s *Session) AnswerName(letters string, now time.Time) (Result, bool) {
	if !s.waiting || letters == "" {
		return Result{}, false
	}
	answer, ok := code.Prosign(letters)
	if !ok {
		for _, r := range letters {
			if _, ok := code.Character(r); !ok {
				return Result{}, false
			}
		}
		answer = code.Symbol{Text: strings.ToUpper(letters)}
	}
	return s.score(answer, now), true
}

// AnswerPattern scores a keyed pattern as the answer to the current prompt.
// A pattern with no character scores wrong, with an empty Answer.Text. It
// returns false, and changes nothing, when no prompt awaits an answer.
func (s *Session) AnswerPattern(pattern string, now time.Time) (Result, bool) {
	if !s.waiting {
		return Result{}, false
	}
	return s.score(s.decode(pattern), now), true
}

// Miss scores the current prompt as wrong with no answer: the learner ran out
// of time or gave up on it. It returns false, and changes nothing, when no
// prompt of one character awaits an answer.
func (s *Session) Miss(now time.Time) (Result, bool) {
	if !s.waiting {
		return Result{}, false
	}
	s.late++
	return s.finish(Result{Prompt: s.current, Response: now.Sub(s.end)}, "", 0), true
}

// done reports whether the session has its full count of answers.
func (s *Session) done() bool { return s.answered >= s.length }

// decode reads a keyed pattern as a character of the course's order, locked
// or not, so .-.-. reads as AR in the prosigns course, and otherwise as any
// character. A pattern with neither has an empty Text.
func (s *Session) decode(pattern string) code.Symbol {
	for _, r := range s.record.Standing.Order {
		if sym, ok := code.Character(r); ok && sym.Pattern == pattern {
			return sym
		}
	}
	if sym, ok := code.Decode(pattern); ok {
		return sym
	}
	return code.Symbol{Pattern: pattern}
}

// intro returns the introduction of the first character waiting for one.
func (s *Session) intro() Prompt {
	sym := symbol(s.intros[0])
	s.intros = s.intros[1:]
	return Prompt{Words: []code.Word{{sym}}, Intro: true, Meaning: code.Meaning(sym.Text)}
}

func (s *Session) score(answer code.Symbol, now time.Time) Result {
	res := Result{
		Prompt:   s.current,
		Answer:   answer,
		Correct:  answer.Pattern == s.current.Pattern,
		Response: now.Sub(s.end),
	}
	text := answered(answer)
	var mistaken rune
	if !res.Correct {
		mistaken = code.Unreadable
		if answer.Pattern != "" {
			answer = s.decode(answer.Pattern)
		}
		if utf8.RuneCountInString(answer.Text) == 1 {
			mistaken = answer.Rune()
		}
	}
	return s.finish(res, text, mistaken)
}

// finish records res, the result of the current prompt answered with text and
// with mistaken in the prompt's place, and returns it with what it unlocked.
func (s *Session) finish(res Result, text string, mistaken rune) Result {
	s.waiting = false
	s.begin(s.current.Text, text)
	sent := Sent{Char: res.Prompt.Rune(), CharResult: NewCharResult(res.Correct, res.Response), Mistaken: mistaken}
	if s.untimed {
		res.Response, sent.Response = 0, 0
	}
	s.add(sent)
	s.count(res.Correct)
	res.Unlocked = s.unlock()
	s.remember(res.Prompt.Rune())
	return res
}

// begin starts the description Answered returns, for a prompt of text sent
// answered with text typed.
func (s *Session) begin(sent, typed string) {
	level := s.record.Standing.Level
	s.scored = Answered{Level: level, Next: level, Sent: code.Transcribe(sent), Text: code.Transcribe(typed)}
}

// add records the result of one sent character.
func (s *Session) add(sent Sent) {
	st, ok := s.record.Stats[sent.Char]
	if !ok {
		st = &CharStats{}
		s.record.Stats[sent.Char] = st
	}
	st.add(sent.CharResult)
	s.record.Note(sent)
	s.results = append(s.results, sent)
	s.asked[sent.Char] = true
	s.scored.Results = append(s.scored.Results, sent)
}

// count records one answer toward the course.
func (s *Session) count(correct bool) {
	s.answered++
	if correct {
		s.right++
	}
	s.record.Standing.Add(correct)
	s.scored.Answers = append(s.scored.Answers, correct)
}

// unlock unlocks the course's next character once its answers pass. It
// returns the character, or zero, and queues its introduction unless the
// learner knows it.
func (s *Session) unlock() rune {
	if !s.record.unlock() {
		return 0
	}
	r := s.record.Standing.Newest()
	s.scored.Next = s.record.Standing.Level
	s.unlocks = append(s.unlocks, r)
	if !s.knows(r) {
		s.intros = append(s.intros, r)
	}
	return r
}

// knows reports whether the session's record or one passed to Know has answers
// for r. A course whose order changed can hold answers for a character it has
// yet to unlock.
func (s *Session) knows(r rune) bool {
	if _, ok := s.record.Stats[r]; ok {
		return true
	}
	return slices.ContainsFunc(s.known, func(k *Record) bool {
		if k == nil {
			return false
		}
		_, ok := k.Stats[r]
		return ok
	})
}

// answered returns the text of an answer, or code.Unreadable for a keyed
// pattern no character has.
func answered(answer code.Symbol) string {
	if answer.Text == "" {
		return string(code.Unreadable)
	}
	return answer.Text
}

func symbol(r rune) code.Symbol {
	sym, _ := code.Character(r)
	return sym
}
