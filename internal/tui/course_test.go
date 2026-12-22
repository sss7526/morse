package tui

import (
	"slices"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

func TestCourseTurnsItsPages(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now), sitting(sendCharacters, h.now)}
	h.store.chars = map[drill.Course][]store.CharAnswer{sendCharacters: {{Started: h.now, Char: "K", Mistaken: "M"}}}
	s := h.openCourse(1)
	assert.Equal(t, sendCharacters, s.course)
	assert.Contains(t, h.view(), "Send Characters   Trend   Characters")
	assert.Contains(t, h.view(), "by day")
	assert.Len(t, s.trend.sittings, 1, "its own sittings alone")

	h.press("right")
	assert.Contains(t, h.view(), "weakest first")
	assert.Contains(t, h.view(), "keyed instead")
	h.press("left")
	assert.Contains(t, h.view(), "by day")

	h.press("esc")
	o := current[*overview](h)
	assert.Equal(t, 1, o.courses.selected)
	assert.Contains(t, h.view(), "> Send Characters")
	assert.Nil(t, o.init(), "the sittings are read")
}

func TestCourseIgnoresHeldPageKeys(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	s := h.openCourse(0)

	h.send(held("enter"))
	h.send(held("right"))
	assert.Zero(t, s.page)
	span := s.trend.span
	h.send(held("down"))
	assert.NotEqual(t, span, s.trend.span)
}

func TestCourseBeforeItsAnswersArrive(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	h.openOverview()
	h.press("right")
	h.press("enter")
	first := current[*courseScreen](h)
	assert.Contains(t, h.view(), readingNotice)
	h.press("down")
	h.press("right")
	h.press("down")
	assert.Contains(t, h.view(), readingNotice)
	h.press("esc")

	h.press("down")
	h.press("enter")
	second := current[*courseScreen](h)
	h.send(first.init()())
	assert.Contains(t, h.view(), readingNotice, "the answers belong to the course left")
	h.send(second.init()())
	assert.NotContains(t, h.view(), readingNotice)
}

func TestCourseSaysTheAnswersCouldNotBeRead(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	h.openOverview()
	h.store.err = assert.AnError

	h.press("right")
	h.press("enter")
	h.send(current[*courseScreen](h).init()())

	assert.Contains(t, h.view(), "The answers could not be read: "+assert.AnError.Error())
}

func TestCourseKeepsItsSize(t *testing.T) {
	h := newHarness(t, nil)
	var answers []store.CharAnswer
	for _, r := range koch.Order {
		s, ok := code.Character(r)
		require.True(t, ok)
		answers = slices.Concat(answers, slices.Repeat([]store.CharAnswer{{Started: h.now, Char: s.Label(), Mistaken: "SK"}}, 50),
			slices.Repeat([]store.CharAnswer{{Started: h.now, Char: s.Label(), Mistaken: "AR"}}, 50))
	}
	for _, sitting := range everyCourse(h) {
		h.store.sittings = append(h.store.sittings, sitting)
		o := newOverview(h.cfg, drill.Listen)
		sitting.Level, sitting.Next = 2, 9
		o.sittings = []store.SittingTotal{sitting}
		s := newCourseScreen(o, sitting.Course)
		pages := []string{s.view()}
		s.take(charAnswersMsg{course: sitting.Course, answers: answers}, h.now)
		pages = append(pages, s.view())
		s.page = 1
		for range len(s.characters.characters) {
			pages = append(pages, s.view())
			s.move(1)
		}
		for _, p := range pages {
			assert.Equal(t, 80, lipgloss.Width(p), "%v\n%s", sitting.Course, p)
			assert.Equal(t, 23, lipgloss.Height(p), "%v\n%s", sitting.Course, p)
		}
	}
}
