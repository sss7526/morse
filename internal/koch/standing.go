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
	// passPercent is the accuracy a full Window needs to unlock the next
	// character.
	passPercent = 90
)

// ErrStanding reports a Standing that Validate rejects.
var ErrStanding = errors.New("koch: invalid standing")

// Standing is where a course stands in its order: how many of the order's
// characters are unlocked, and the answers given since the last unlock.
type Standing struct {
	Order string `json:"order"`
	// Level is how many characters of Order are unlocked, or 0 for a course
	// outside the Koch progression, whose characters are all open.
	Level int `json:"level"`
	// Recent holds the answers given since the last promotion, newest last,
	// at most Window of them.
	Recent []bool `json:"recent"`
}

// NewStanding starts a course in order at StartLevel.
func NewStanding(order string) Standing {
	return Standing{Order: order, Level: StartLevel}
}

// Validate checks that every character in the order has a Morse pattern,
// is no lowercase letter and appears once, and that the level and window
// fit the order.
func (s Standing) Validate() error {
	order := []rune(s.Order)
	if len(order) < StartLevel {
		return fmt.Errorf("%w: order %q has fewer than %d characters", ErrStanding, s.Order, StartLevel)
	}
	seen := map[rune]bool{}
	for _, r := range order {
		sym, ok := code.Character(r)
		if !ok || sym.Text != string(r) {
			return fmt.Errorf("%w: order character %q is not an uppercase character with a Morse pattern", ErrStanding, r)
		}
		if seen[r] {
			return fmt.Errorf("%w: order repeats %q", ErrStanding, r)
		}
		seen[r] = true
	}
	if s.Level != 0 && s.Level < StartLevel || s.Level > len(order) {
		return fmt.Errorf("%w: level %d, want %d to %d", ErrStanding, s.Level, StartLevel, len(order))
	}
	if len(s.Recent) > Window {
		return fmt.Errorf("%w: %d recent answers, want at most %d", ErrStanding, len(s.Recent), Window)
	}
	return nil
}

// Characters returns the unlocked characters in course order.
func (s Standing) Characters() []rune {
	order := []rune(s.Order)
	if s.Level == 0 {
		return order
	}
	return order[:min(s.Level, len(order))]
}

// Newest returns the most recently unlocked character, or 0 at level 0.
func (s Standing) Newest() rune {
	if s.Level == 0 {
		return 0
	}
	chars := s.Characters()
	return chars[len(chars)-1]
}

// Complete reports whether every character in the order is unlocked.
func (s Standing) Complete() bool {
	return s.Level == 0 || s.Level >= utf8.RuneCountInString(s.Order)
}

// Accuracy returns the correct and total answers in Recent.
func (s Standing) Accuracy() (correct, total int) {
	return running.Count(s.Recent), len(s.Recent)
}

// Add adds an answer to Recent.
func (s *Standing) Add(correct bool) {
	s.Recent = running.Append(s.Recent, correct, Window)
}

// Passes reports whether Recent holds a full Window at passPercent or
// better.
func (s Standing) Passes() bool {
	right, total := s.Accuracy()
	return total == Window && right*100 >= total*passPercent
}

// Unlock unlocks the next character, clears Recent and returns true once
// Recent passes and newest says that the learner knows the newest character.
// Accuracy over all the answers cannot say so: past level 20 the characters
// already known fill most of the window.
func (s *Standing) Unlock(newest bool) bool {
	if !newest || !s.Passes() || s.Complete() {
		return false
	}
	s.Level++
	s.Recent = nil
	return true
}
