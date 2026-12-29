package koch

import (
	"unicode/utf8"

	"github.com/sss7526/morse/internal/window"
)

const (
	// StartLevel is the number of characters a new course opens with.
	StartLevel = 2
	// Window is how many answers the promotion rule looks back over.
	Window = 50
	// PassPercent is the accuracy a full Window needs to unlock the next
	// character.
	PassPercent = 90
)

// Standing is where a course stands in its order: how many of the order's
// characters are unlocked, and the answers given since the last unlock.
type Standing struct {
	Order string
	// Level is how many characters of Order are unlocked, or 0 for a course
	// outside the Koch progression, whose characters are all open.
	Level int
	// Recent holds the answers given since the last promotion, newest last,
	// at most Window of them.
	Recent []bool
}

// NewStanding starts a course in order at StartLevel.
func NewStanding(order string) Standing {
	return Standing{Order: order, Level: StartLevel}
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
	return window.Count(s.Recent), len(s.Recent)
}

// Add adds an answer to Recent.
func (s *Standing) Add(correct bool) {
	s.Recent = window.Append(s.Recent, correct, Window)
}

// Passes reports whether Recent holds a full Window at PassPercent or
// better.
func (s Standing) Passes() bool {
	right, total := s.Accuracy()
	return total == Window && right*100 >= total*PassPercent
}

// Unlock unlocks the next character, clears Recent and returns true once
// Recent passes and settled says that the learner knows the newest character
// and tells it from those that sound like it. Accuracy over all the answers
// cannot say so: past level 20 the other characters fill most of the window.
func (s *Standing) Unlock(settled bool) bool {
	if !settled || !s.Passes() || s.Complete() {
		return false
	}
	s.Level++
	s.Recent = nil
	return true
}
