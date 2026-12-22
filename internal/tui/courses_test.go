package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/stats"
)

func TestCourseListShowsEachCourse(t *testing.T) {
	h := newHarness(t, seen(12, drill.Listen))
	l := courseList{courses: []stats.Course{
		{Course: listenCharacters, Practiced: 12*time.Hour + 40*time.Minute, Scores: []float64{0, 0.5, 0.6, 0.75, 0.99, 1}},
		{Skill: drill.Listen, Material: drill.MyCalls, Practiced: time.Minute, DaysAgo: 1, Scores: []float64{1}},
		{Skill: drill.Send, Material: drill.Abbreviations, Practiced: 100 * time.Hour, DaysAgo: 123, Scores: []float64{0.8}},
	}}
	right, total := h.cfg.Progress.Standing(listenCharacters).Accuracy()

	l.move(1)

	assert.Equal(t, strings.Join([]string{
		"  course               level     last 12 sessions score       time  last",
		"  Listen Characters    12 of 41  ▁▁▂▄▇█           " + strings.Repeat(" ", 5-len(percent(right, total))) + percent(right, total) + "  12 h 40 m  today",
		"> Listen My calls      -         █                    -      1 min  yesterday",
		"  Send Abbreviations   10 of 28  ▅                    -      100 h  123 days ago",
	}, "\n"), trimRight(ansi.Strip(l.view(h.cfg))))
}

func TestScoreBarsOnTheirBounds(t *testing.T) {
	scores := make([]float64, 8)
	for i := range scores {
		scores[i] = float64(7+i) / 14
	}
	assert.Equal(t, string(levels), scoreBars(scores))
}

func TestDaysAgo(t *testing.T) {
	for n, want := range map[int]string{0: "today", 1: "yesterday", 2: "2 days ago", 729: "729 days ago", 730: "2 years ago"} {
		assert.Equal(t, want, daysAgo(n))
	}
}

func TestCourseListScrolls(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	l := &h.openOverview().courses
	h.press("right")
	require.Greater(t, len(l.courses), courseRows)
	last := l.courses[len(l.courses)-1]
	name := "> " + last.Skill.Label() + " " + last.Material.Label()
	assert.NotContains(t, h.view(), name[2:])
	assert.Contains(t, h.view(), "1 to 16 of 21")

	h.press("up")
	assert.Contains(t, h.view(), name)
	assert.Contains(t, h.view(), "6 to 21 of 21")
	for range courseRows - 1 {
		h.press("up")
	}
	assert.Contains(t, h.view(), "6 to 21 of 21", "the list stays until the selection leaves it")
	h.press("up")
	assert.Contains(t, h.view(), "5 to 20 of 21")
	for range courseRows {
		h.press("down")
	}
	assert.Contains(t, h.view(), "6 to 21 of 21")
}
