package koch

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/running"
)

const (
	// StartLevel is the number of characters a new course opens with.
	StartLevel = 2
	// Window is how many answers the promotion rule looks back over.
	Window = 50
	// passPercent is the accuracy over a full Window that unlocks the next
	// character.
	passPercent = 90
)

// ErrProgress reports a Progress that Validate rejects.
var ErrProgress = errors.New("koch: invalid progress")

// Progress is one training mode's place in the course.
type Progress struct {
	Order string `json:"order"`
	Level int    `json:"level"`
	// Recent holds the answers given since the last promotion, newest last,
	// at most Window of them.
	Recent []bool `json:"recent"`
}

// NewProgress starts a course in order at StartLevel.
func NewProgress(order string) Progress {
	return Progress{Order: order, Level: StartLevel}
}

// Validate checks that every character in the order has a Morse pattern,
// is no lowercase letter and appears once, and that the level and window
// fit the order.
func (p Progress) Validate() error {
	order := []rune(p.Order)
	if len(order) < StartLevel {
		return fmt.Errorf("%w: order %q has fewer than %d characters", ErrProgress, p.Order, StartLevel)
	}
	seen := map[rune]bool{}
	for _, r := range order {
		sym, ok := code.Character(r)
		if !ok || sym.Text != string(r) {
			return fmt.Errorf("%w: order character %q is not an uppercase character with a Morse pattern", ErrProgress, r)
		}
		if seen[r] {
			return fmt.Errorf("%w: order repeats %q", ErrProgress, r)
		}
		seen[r] = true
	}
	if p.Level < StartLevel || p.Level > len(order) {
		return fmt.Errorf("%w: level %d, want %d to %d", ErrProgress, p.Level, StartLevel, len(order))
	}
	if len(p.Recent) > Window {
		return fmt.Errorf("%w: %d recent answers, want at most %d", ErrProgress, len(p.Recent), Window)
	}
	return nil
}

// Characters returns the unlocked characters in course order.
func (p Progress) Characters() []rune {
	order := []rune(p.Order)
	return order[:min(p.Level, len(order))]
}

// Newest returns the most recently unlocked character.
func (p Progress) Newest() rune {
	chars := p.Characters()
	return chars[len(chars)-1]
}

// Complete reports whether every character in the order is unlocked.
func (p Progress) Complete() bool {
	return p.Level >= utf8.RuneCountInString(p.Order)
}

// Accuracy returns the correct and total answers in Recent.
func (p Progress) Accuracy() (correct, total int) {
	return running.Count(p.Recent), len(p.Recent)
}

// Record adds an answer to Recent. Once Recent holds a full Window at
// passPercent or better, Record unlocks the next character, clears Recent and
// returns true.
func (p *Progress) Record(correct bool) bool {
	p.Recent = running.Append(p.Recent, correct, Window)
	right, total := p.Accuracy()
	if total < Window || right*100 < total*passPercent || p.Complete() {
		return false
	}
	p.Level++
	p.Recent = nil
	return true
}
