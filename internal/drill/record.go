package drill

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/running"
)

const (
	// HistoryLength is how many answers per character CharStats keeps.
	HistoryLength = 10
	// NewestNeeds is how many of its answers in CharStats a course's newest
	// character needs right before the next one unlocks.
	NewestNeeds = 8
)

// Record is one course's saved state: its standing and the statistics of its
// characters.
type Record struct {
	Standing koch.Standing `json:"standing"`
	// Stats is keyed by character, a prosign by its rune.
	Stats map[rune]*CharStats `json:"stats"`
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

// Validate checks the standing, and that every character has statistics.
func (r *Record) Validate() error {
	if err := r.Standing.Validate(); err != nil {
		return err
	}
	for key, stats := range r.Stats {
		if stats == nil {
			return fmt.Errorf("drill: invalid stats entry %q", key)
		}
	}
	return nil
}

// Held returns how many recent answers to the newest character are right,
// and whether they alone keep the next character locked.
func (r *Record) Held() (right int, held bool) {
	right = r.Stats[r.Standing.Newest()].right()
	return right, r.Standing.Passes() && !r.Standing.Complete() && right < NewestNeeds
}

// unlock unlocks the course's next character once the course's answers and
// the newest character's own pass, and reports whether it did.
func (r *Record) unlock() bool {
	return r.Standing.Unlock(r.Stats[r.Standing.Newest()].right() >= NewestNeeds)
}

// CharStats tracks one character's recent answers within one course.
type CharStats struct {
	// Results holds the latest HistoryLength answers, newest last.
	Results []CharResult `json:"results"`
}

// CharResult is one answer to a character.
type CharResult struct {
	Correct bool `json:"correct"`
	// Response is the response time of a right answer in whole milliseconds,
	// at least one. It is zero for a wrong answer, and in the courses that
	// time no characters.
	Response time.Duration `json:"response,omitempty"`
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
	c.Results = running.Append(c.Results, r, HistoryLength)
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
