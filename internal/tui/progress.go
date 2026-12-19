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
	if course.Material == drill.MyCalls {
		return callsLine(cfg.Settings.Calls(), c)
	}
	return progressLine(c, cfg.Progress.Started(course))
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
	window := windowText(right, total)
	switch {
	case c.Complete() && total == 0:
		window = "course complete"
	case c.Complete():
		window += ", course complete"
	case total == 0 && started:
		return line
	case total == 0:
		window = "not started"
	}
	return line + "  (" + window + ")"
}

// callsLine summarizes the learner's callsigns and the My calls course's
// accuracy over its recent answers, or says how to add callsigns.
func callsLine(list content.CallList, c koch.Progress) string {
	if list.Empty() {
		return "add your callsign and contacts in settings (O)"
	}
	right, total := c.Accuracy()
	window := windowText(right, total)
	if total == 0 {
		window = "not started"
	}
	return fmt.Sprintf("%s  (%s)", callsSummary(list), window)
}

// windowText gives the accuracy over a course's recent answers.
func windowText(right, total int) string {
	return fmt.Sprintf("last %d: %s", total, percent(right, total))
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
