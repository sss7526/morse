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

// responseWeight is the share a new response time takes in the moving
// average.
const responseWeight = 0.3

// Record is one course's saved state: its standing and the statistics of its
// characters.
type Record struct {
	Standing koch.Standing `json:"standing"`
	// Stats is keyed by character.
	Stats map[string]*CharStats `json:"stats"`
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
	return &Record{Standing: koch.NewStanding(order), Stats: map[string]*CharStats{}}
}

// Validate checks the standing, and that every stats key is a character.
func (r *Record) Validate() error {
	if err := r.Standing.Validate(); err != nil {
		return err
	}
	for key, stats := range r.Stats {
		if utf8.RuneCountInString(key) != 1 || stats == nil {
			return fmt.Errorf("drill: invalid stats entry %q", key)
		}
	}
	return nil
}

// Held returns how many recent answers to the newest character are right,
// and whether they alone keep the next character locked.
func (r *Record) Held() (right int, held bool) {
	right = r.Stats[string(r.Standing.Newest())].right()
	return right, r.Standing.Passes() && !r.Standing.Complete() && right < NewestNeeds
}

// unlock unlocks the course's next character once the course's answers and
// the newest character's own pass, and reports whether it did.
func (r *Record) unlock() bool {
	return r.Standing.Unlock(r.Stats[string(r.Standing.Newest())].right() >= NewestNeeds)
}

// CharStats tracks one character's recent answers within one course.
type CharStats struct {
	// Results holds the latest answers, newest last.
	Results []bool `json:"results"`
	// Response is a moving average of correct-answer response times. Zero
	// means no correct answer yet.
	Response time.Duration `json:"response"`
}

// right counts the recent answers that are right, none of them for a nil c.
func (c *CharStats) right() int {
	if c == nil {
		return 0
	}
	return running.Count(c.Results)
}

func (c *CharStats) accuracy() (float64, bool) {
	if c == nil || len(c.Results) == 0 {
		return 0, false
	}
	return float64(c.right()) / float64(len(c.Results)), true
}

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
	c.Results = running.Append(c.Results, correct, HistoryLength)
}
