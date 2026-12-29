package drill

import (
	"slices"
	"time"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/window"
)

const (
	// HistoryLength is how many answers per character CharStats keeps.
	HistoryLength = 10
	// NewestNeeds is how many of its answers in CharStats a course's newest
	// character needs right before the next one unlocks.
	NewestNeeds = 8
	// LookalikeNeeds is how many right answers in a row each lookalike of the
	// newest character needs at the level before the next one unlocks.
	LookalikeNeeds = 2
)

// Record is one course's saved state: its standing and the statistics of its
// characters.
type Record struct {
	Standing koch.Standing
	// Stats is keyed by character, a prosign by its rune.
	Stats map[rune]*CharStats
	// Streaks holds each character's right answers in a row at the level, up
	// to its last answer.
	Streaks map[rune]int
	// Mixed holds the characters the learner answered for the newest one, or
	// the newest for them, at the level.
	Mixed map[rune]bool
}

// NewCourseRecord starts a record for course c over the base order: its
// material's order (see Material.order), at the level its material starts at.
func NewCourseRecord(c Course, base string) *Record {
	r := newRecord(c.Material.order(base))
	r.Standing.Level = c.Material.startLevel(base)
	return r
}

// newRecord starts a record for a course in order.
func newRecord(order string) *Record {
	return &Record{Standing: koch.NewStanding(order), Stats: map[rune]*CharStats{}}
}

// Fit sets the record's order to the one c's material takes from base and
// moves its level to the nearest the course has: a change to a material's
// items can change both. A My calls record keeps level 0, and
// NewCallsSession sets its order.
func (r *Record) Fit(c Course, base string) {
	order := c.Material.order(base)
	r.Standing.Order = order
	if c.Material == MyCalls {
		r.Standing.Level = 0
		return
	}
	r.Standing.Level = min(max(r.Standing.Level, c.Material.startLevel(base)), utf8.RuneCountInString(order))
}

// Held returns how many recent answers to the newest character are right,
// and whether they alone keep the next character locked.
func (r *Record) Held() (right int, held bool) {
	right = r.Stats[r.Standing.Newest()].right()
	return right, r.Standing.Passes() && !r.Standing.Complete() && right < NewestNeeds
}

// Note counts one answer given at the record's level toward Streaks and
// Mixed. A drill notes each answer as it comes, and loading a record notes
// the level's answers again, oldest first.
func (r *Record) Note(sent Sent) {
	if r.Streaks == nil {
		r.Streaks = map[rune]int{}
	}
	if r.Mixed == nil {
		r.Mixed = map[rune]bool{}
	}
	if sent.Correct {
		r.Streaks[sent.Char]++
		return
	}
	r.Streaks[sent.Char] = 0
	if sent.Mistaken == 0 || sent.Mistaken == code.Unreadable {
		return
	}
	switch r.Standing.Newest() {
	case sent.Mistaken:
		r.Mixed[sent.Char] = true
	case sent.Char:
		r.Mixed[sent.Mistaken] = true
	}
}

// unlock unlocks the course's next character once the course's answers, the
// newest character's own and its lookalikes' pass, and reports whether it
// did. The new level starts with no streaks and no mix-ups.
func (r *Record) unlock() bool {
	settled := r.Stats[r.Standing.Newest()].right() >= NewestNeeds && len(r.unsettled()) == 0
	if !r.Standing.Unlock(settled) {
		return false
	}
	r.Streaks, r.Mixed = nil, nil
	return true
}

// unsettled returns the lookalikes of the newest character that still need
// right answers, in course order.
func (r *Record) unsettled() []rune {
	return slices.DeleteFunc(r.lookalikes(), func(c rune) bool { return r.Streaks[c] >= LookalikeNeeds })
}

// lookalikes returns the unlocked characters that sound like the newest, by
// code.Alike or by the learner's own mix-ups, in course order. A course at
// level 0 has no newest character and so none.
func (r *Record) lookalikes() []rune {
	newest := r.Standing.Newest()
	if newest == 0 {
		return nil
	}
	var out []rune
	for _, c := range r.Standing.Characters() {
		if c != newest && (r.Mixed[c] || code.Alike(symbol(c), symbol(newest))) {
			out = append(out, c)
		}
	}
	return out
}

// CharStats tracks one character's recent answers within one course.
type CharStats struct {
	// Results holds the latest HistoryLength answers, newest last.
	Results []CharResult
}

// CharResult is one answer to a character.
type CharResult struct {
	Correct bool
	// Response is the response time of a right answer in whole milliseconds,
	// at least one. It is zero for a wrong answer, and in the courses that
	// time no characters.
	Response time.Duration
}

// NewCharResult returns the result of an answer timed at response, which is
// negative when the answer came before the prompt ended.
func NewCharResult(correct bool, response time.Duration) CharResult {
	if !correct {
		return CharResult{}
	}
	return CharResult{Correct: true, Response: max(response.Round(time.Millisecond), time.Millisecond)}
}

// add adds an answer and drops the oldest past HistoryLength.
func (c *CharStats) add(r CharResult) {
	c.Results = window.Append(c.Results, r, HistoryLength)
}

// right counts the recent answers that are right, none of them for a nil c.
func (c *CharStats) right() int {
	if c == nil {
		return 0
	}
	n := 0
	for _, r := range c.Results {
		if r.Correct {
			n++
		}
	}
	return n
}

// accuracy returns the share of the recent answers that are right, 0 when
// there are none.
func (c *CharStats) accuracy() float64 {
	if c == nil || len(c.Results) == 0 {
		return 0
	}
	return float64(c.right()) / float64(len(c.Results))
}

// response returns the mean response time of the recent right answers, or 0
// when none is timed.
func (c *CharStats) response() time.Duration {
	if c == nil {
		return 0
	}
	var sum time.Duration
	n := 0
	for _, r := range c.Results {
		if r.Response > 0 {
			sum += r.Response
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / time.Duration(n)
}
