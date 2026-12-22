package drill

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/running"
)

// historyLength is how many answers per character CharStats keeps.
const historyLength = 10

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

// CharStats tracks one character's recent answers within one course.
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
