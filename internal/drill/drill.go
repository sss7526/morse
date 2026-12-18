// Package drill runs Koch character drills: it chooses prompts, scores
// answers, times responses, and records progress. It takes every timestamp
// as an argument and never reads the clock.
package drill

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/running"
)

// Kind is a training mode.
type Kind string

const (
	// Listen plays a character and asks for its key.
	Listen Kind = "listen"
	// Read shows a character's code and asks for its key.
	Read Kind = "read"
	// Flash blinks a character's code as light and asks for its key.
	Flash Kind = "flash"
	// Send shows a character and asks for its code on a key or paddle.
	Send Kind = "send"
)

// Kinds lists the modes in menu order.
var Kinds = []Kind{Listen, Read, Flash, Send}

// historyLength is how many answers per character CharStats keeps.
const historyLength = 10

// CharStats tracks one character's recent answers within one mode.
type CharStats struct {
	// Results holds the latest answers, newest last.
	Results []bool `json:"results"`
	// Response is a moving average of correct-answer response times. Zero
	// means no correct answer yet.
	Response time.Duration `json:"response"`
}

func (c *CharStats) accuracy() (float64, bool) {
	if c == nil || len(c.Results) == 0 {
		return 0, false
	}
	return float64(running.Count(c.Results)) / float64(len(c.Results)), true
}

// Record is one mode's saved state.
type Record struct {
	Course koch.Progress `json:"course"`
	// Stats is keyed by character.
	Stats map[string]*CharStats `json:"stats"`
}

// NewRecord starts a record for a course in order.
func NewRecord(order string) *Record {
	return &Record{Course: koch.NewProgress(order), Stats: map[string]*CharStats{}}
}

// Validate checks the course, and that every stats key is a character.
func (r *Record) Validate() error {
	if err := r.Course.Validate(); err != nil {
		return err
	}
	for key, stats := range r.Stats {
		if utf8.RuneCountInString(key) != 1 || stats == nil {
			return fmt.Errorf("drill: invalid stats entry %q", key)
		}
	}
	return nil
}

// Prompt is what a session presents next: one character in a session of
// Characters or Prosigns, an item of any other material, or a new character
// to introduce.
type Prompt struct {
	Word code.Word
	// Intro marks a new character, alone in Word, to show and play without
	// asking for an answer.
	Intro bool
	// Meaning holds what the prompt stands for, or "": a prosign's or ='s
	// meaning for a character, a Q-code's or an abbreviation's for an item.
	Meaning string
}

// Result is one scored answer.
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

// Session is one run of prompts in a course.
type Session struct {
	kind     Kind
	material Material
	record   *Record
	rng      *rand.Rand
	length   int
	results  []Result
	intros   []rune
	last     []rune

	// current is the character awaiting an answer while waiting is set. Its
	// response time runs from end, which Expect sets.
	current code.Symbol
	end     time.Time
	waiting bool

	// known is another record whose characters need no introduction, or nil.
	known *Record

	// answered counts the answers toward the course, and right those
	// answered right.
	answered int
	right    int
	// unlocks holds the characters the session unlocked, in order.
	unlocks []rune

	// item is the item awaiting an answer, or nil, and lastItem the text of
	// the last item a whole material drew.
	item      code.Word
	lastItem  string
	items     int
	fullItems int

	// src draws the items of a whole material, or is nil.
	src itemSource
	// pending is the callsign a My calls session plays once the
	// introductions its characters brought have run, and met holds the
	// characters the session has introduced.
	pending string
	met     map[rune]bool
}

// NewSession starts a session of length answers in course c. A course with
// no material plays characters. The session first introduces the characters
// the record has no answers for.
func NewSession(c Course, record *Record, length int, rng *rand.Rand) *Session {
	material := c.Material
	if material == "" {
		material = Characters
	}
	s := &Session{kind: c.Kind, material: material, record: record, rng: rng, length: length, src: material.source()}
	for _, r := range record.Course.Characters() {
		if _, seen := record.Stats[string(r)]; !seen {
			s.intros = append(s.intros, r)
		}
	}
	return s
}

// Know skips the introduction of every character that other has answers
// for, now and when the course unlocks it: the learner met those characters
// in another course of the same skill.
func (s *Session) Know(other *Record) {
	s.known = other
	s.intros = slices.DeleteFunc(s.intros, s.knows)
}

func (s *Session) knows(r rune) bool {
	if s.known == nil {
		return false
	}
	_, ok := s.known.Stats[string(r)]
	return ok
}

// count records one answer toward the course. It returns the character the
// answer unlocked, or zero, and queues that character's introduction unless
// the record passed to Know has answers for it.
func (s *Session) count(correct bool) rune {
	s.answered++
	if correct {
		s.right++
	}
	if !s.record.Course.Record(correct) {
		return 0
	}
	r := s.record.Course.Newest()
	s.unlocks = append(s.unlocks, r)
	if !s.knows(r) {
		s.intros = append(s.intros, r)
	}
	return r
}

// Course returns the course as it stands now.
func (s *Session) Course() koch.Progress { return s.record.Course }

// done reports whether the session has its full count of answers.
func (s *Session) done() bool { return s.answered >= s.length }

// Score returns the answers toward the course so far, and how many were
// right.
func (s *Session) Score() (right, answered int) { return s.right, s.answered }

// Length returns the number of answers the session asks for.
func (s *Session) Length() int { return s.length }

// Next chooses the next prompt, or returns false once the session is done.
// Introductions come first. After them a session of Characters or Prosigns
// asks for one unlocked character, drawn with a weight from its stats. A
// session of Groups asks for GroupLength characters drawn with the same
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
	case s.material.Sequence():
		return s.nextItem(), true
	}
	s.current, s.end, s.waiting = symbol(s.pick()), time.Time{}, true
	return Prompt{Word: code.Word{s.current}, Meaning: code.Meaning(s.current.Text)}, true
}

// intro returns the introduction of the first character waiting for one.
func (s *Session) intro() Prompt {
	sym := symbol(s.intros[0])
	s.intros = s.intros[1:]
	return Prompt{Word: code.Word{sym}, Intro: true, Meaning: code.Meaning(sym.Text)}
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

// decode reads a keyed pattern as a character of the course's order, locked
// or not, so .-.-. reads as AR in the prosigns course, and otherwise as any
// character. A pattern with neither has an empty Text.
func (s *Session) decode(pattern string) code.Symbol {
	for _, r := range s.record.Course.Order {
		if sym, ok := code.Character(r); ok && sym.Pattern == pattern {
			return sym
		}
	}
	if sym, ok := code.Decode(pattern); ok {
		return sym
	}
	return code.Symbol{Pattern: pattern}
}

func (s *Session) score(answer code.Symbol, now time.Time) Result {
	s.waiting = false
	res := Result{
		Prompt:   s.current,
		Answer:   answer,
		Correct:  answer.Pattern == s.current.Pattern,
		Response: now.Sub(s.end),
	}
	s.stats(res.Prompt.Text).add(res.Correct, res.Response)
	res.Unlocked = s.count(res.Correct)
	s.results = append(s.results, res)
	s.remember(res.Prompt.Rune())
	return res
}

// remember notes a character drawn, so pick can refuse a third in a row.
func (s *Session) remember(r rune) {
	s.last = running.Append(s.last, r, 2)
}

func (s *Session) stats(text string) *CharStats {
	st, ok := s.record.Stats[text]
	if !ok {
		st = &CharStats{}
		s.record.Stats[text] = st
	}
	return st
}

// responseWeight is the share a new response time takes in the moving
// average.
const responseWeight = 0.3

func (c *CharStats) add(correct bool, response time.Duration) {
	c.addResult(correct)
	if !correct {
		return
	}
	response = max(response, 0)
	if c.Response == 0 {
		c.Response = response
		return
	}
	c.Response = running.Toward(c.Response, response, responseWeight)
}

func (c *CharStats) addResult(correct bool) {
	c.Results = running.Append(c.Results, correct, historyLength)
}

// weights returns one selection weight per character. A character starts at
// 1, gains up to 2 for errors and up to 1 for responding slower than the
// median, and the newest character doubles while its accuracy trails the
// others'. A character drawn twice in a row drops to zero.
func weights(chars []rune, stats map[string]*CharStats, newest rune, last []rune) []float64 {
	var responses []time.Duration
	for _, r := range chars {
		if st := stats[string(r)]; st != nil && st.Response > 0 {
			responses = append(responses, st.Response)
		}
	}
	var median time.Duration
	if len(responses) > 0 {
		slices.Sort(responses)
		median = responses[len(responses)/2]
	}

	var othersAcc float64
	others := 0
	for _, r := range chars {
		if r == newest {
			continue
		}
		if acc, ok := stats[string(r)].accuracy(); ok {
			othersAcc += acc
			others++
		}
	}
	if others > 0 {
		othersAcc /= float64(others)
	}

	w := make([]float64, len(chars))
	for i, r := range chars {
		st := stats[string(r)]
		acc, _ := st.accuracy()
		w[i] = 1 + 2*(1-acc)
		if median > 0 && st != nil && st.Response > 0 {
			w[i] += min(1, max(0, float64(st.Response)/float64(median)-1))
		}
		if r == newest && acc < othersAcc {
			w[i] *= 2
		}
	}
	if len(chars) > 1 && len(last) == 2 && last[0] == last[1] {
		if i := slices.Index(chars, last[1]); i >= 0 {
			w[i] = 0
		}
	}
	return w
}

// newest returns the character the weights favor while its accuracy trails
// the others': the course's newest, or none in a My calls course, whose
// order follows the learner's list.
func (s *Session) newest() rune {
	if s.material == MyCalls {
		return 0
	}
	return s.record.Course.Newest()
}

// pick draws the next character to play alone or in a group.
func (s *Session) pick() rune { return s.draw(s.last) }

// favor draws the character a whole item should hold. It skips pick's rule
// against a third repeat, which spaces out characters played one by one.
func (s *Session) favor() rune { return s.draw(nil) }

// draw chooses an unlocked character by weight, with last the characters
// drawn most recently.
func (s *Session) draw(last []rune) rune {
	chars := s.record.Course.Characters()
	w := weights(chars, s.record.Stats, s.newest(), last)
	var total float64
	for _, v := range w {
		total += v
	}
	x := s.rng.Float64() * total
	for i, v := range w {
		if x < v {
			return chars[i]
		}
		x -= v
	}
	return chars[len(chars)-1]
}

func symbol(r rune) code.Symbol {
	sym, _ := code.Character(r)
	return sym
}

// Summary describes a finished or stopped session.
type Summary struct {
	Kind    Kind
	Answers int
	Correct int
	// MeanResponse averages the response times of correct answers, counting
	// early answers as zero.
	MeanResponse time.Duration
	Chars        []CharSummary
	Unlocked     []rune
	Course       koch.Progress
	// Items counts the items answered in a session of any material but
	// characters, and FullItems those copied or keyed without an error.
	Items     int
	FullItems int
}

// CharSummary counts one character's answers in a session.
type CharSummary struct {
	Text    string
	Answers int
	Correct int
}

// Summary totals the session's answers, with characters in course order.
func (s *Session) Summary() Summary {
	sum := Summary{
		Kind:      s.kind,
		Answers:   s.answered,
		Correct:   s.right,
		Unlocked:  slices.Clone(s.unlocks),
		Course:    s.record.Course,
		Items:     s.items,
		FullItems: s.fullItems,
	}
	var correct int
	byChar := map[string]*CharSummary{}
	var responses time.Duration
	for _, res := range s.results {
		cs, ok := byChar[res.Prompt.Text]
		if !ok {
			cs = &CharSummary{Text: res.Prompt.Text}
			byChar[res.Prompt.Text] = cs
		}
		cs.Answers++
		if res.Correct {
			cs.Correct++
			correct++
			responses += max(res.Response, 0)
		}
	}
	if correct > 0 {
		sum.MeanResponse = responses / time.Duration(correct)
	}
	for _, r := range s.record.Course.Order {
		if cs, ok := byChar[string(r)]; ok {
			sum.Chars = append(sum.Chars, *cs)
		}
	}
	return sum
}

// Percent formats correct out of total as a whole percentage.
func Percent(correct, total int) string {
	if total == 0 {
		return "-"
	}
	return fmt.Sprintf("%d%%", correct*100/total)
}

// Label returns the mode's display name.
func (k Kind) Label() string {
	return strings.ToUpper(string(k[:1])) + string(k[1:])
}
