package tui

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

// progressWidth is the most columns the newest characters take on a
// progress line, ten single characters with spaces between, so that a
// complete course's line fits an 80-column terminal under a menu row.
const progressWidth = 19

// courseLine summarizes course, whose progress is c: the learner's
// callsigns for My calls, and progressLine for the others.
func courseLine(cfg *Config, course drill.Course, c koch.Progress) string {
	started := cfg.Progress.Started(course)
	if course.Material == drill.MyCalls {
		return callsLine(cfg.Settings.Calls(), c, started)
	}
	return progressLine(c, started)
}

// progressLine summarizes a course: level, the newest characters, and
// accuracy over the promotion window. A started course shows no accuracy
// before the first answer at its level.
func progressLine(c koch.Progress, started bool) string {
	unlocked := c.Characters()
	var newest []string
	width := -1
	for _, r := range slices.Backward(unlocked) {
		label := code.Label(string(r))
		if width+1+lipgloss.Width(label) > progressWidth {
			break
		}
		width += 1 + lipgloss.Width(label)
		newest = append(newest, label)
	}
	slices.Reverse(newest)
	chars := strings.Join(newest, " ")
	if len(newest) < len(unlocked) {
		chars = "… " + chars
	}
	line := fmt.Sprintf("level %d of %d  %s", c.Level, utf8.RuneCountInString(c.Order), chars)
	right, total := c.Accuracy()
	note := windowNote(right, total, started)
	switch {
	case c.Complete() && total == 0:
		note = "course complete"
	case c.Complete():
		note += ", course complete"
	}
	if note == "" {
		return line
	}
	return line + "  (" + note + ")"
}

// callsLine summarizes the learner's callsigns and the My calls course's
// accuracy over its recent answers, or says how to add callsigns. A My calls
// course starts with every character unlocked, so its line leaves out
// progressLine's "course complete".
func callsLine(list content.CallList, c koch.Progress, started bool) string {
	if list.Empty() {
		return "add your callsign and contacts in settings (O)"
	}
	right, total := c.Accuracy()
	if note := windowNote(right, total, started); note != "" {
		return fmt.Sprintf("%s  (%s)", callsSummary(list), note)
	}
	return callsSummary(list)
}

// windowNote gives the note in parentheses at the end of a progress line
// for a course with right of total answers in its window: their accuracy,
// "not started" for a course never answered, or "" for a started course
// with no answer since its last level-up.
func windowNote(right, total int, started bool) string {
	switch {
	case total > 0:
		return fmt.Sprintf("last %d: %s", total, percent(right, total))
	case started:
		return ""
	}
	return "not started"
}

func unlockedLine(chars []rune) string {
	return goodStyle.Render("Unlocked " + labels(chars))
}

// labels shows chars with spaces between.
func labels(chars []rune) string {
	out := make([]string, len(chars))
	for i, r := range chars {
		out[i] = code.Label(string(r))
	}
	return strings.Join(out, " ")
}
