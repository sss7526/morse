package tui

import (
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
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

	h.press("down")
	span := second.trend.span
	h.send(second.init()())
	assert.Equal(t, span, second.trend.span, "a second reading changes nothing")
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

func TestCourseListsItsOwnCharacters(t *testing.T) {
	h := newHarness(t, nil)
	prosigns := drill.Course{Skill: drill.Listen, Material: drill.Prosigns}
	h.store.sittings = []store.SittingTotal{sitting(prosigns, h.now), sitting(listenMyCalls, h.now)}
	answers := []store.CharAnswer{{Started: h.now, Char: "AR"}, {Started: h.now, Char: "K"}, {Started: h.now, Char: "7"}}
	h.store.chars = map[drill.Course][]store.CharAnswer{prosigns: answers, listenMyCalls: answers}
	h.cfg.Progress.Courses[listenMyCalls] = &drill.Record{Standing: koch.Standing{Order: "K"}}
	labels := map[drill.Course][]string{}
	for row := range h.store.sittings {
		s := h.openCourse(row)
		for _, c := range s.characters.characters {
			labels[s.course] = append(labels[s.course], c.Label)
		}
		h.press("esc")
		h.press("esc")
	}

	assert.ElementsMatch(t, []string{"K", "7"}, labels[listenMyCalls], "a callsign removed since had the 7")
	assert.Contains(t, labels[prosigns], "AR")
	assert.NotContains(t, labels[prosigns], "7")
}

func TestCourseTakesTheDaysFromTheClock(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}

	s := h.openCourse(0)

	assert.Equal(t, 50, s.trend.points[trendPoints-1].Answers)
}

func TestCourseHelpsToScrollALongList(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}
	h.store.chars = map[drill.Course][]store.CharAnswer{listenCharacters: {{Started: h.now, Char: "K"}}}
	h.openCourse(0)
	h.press("right")
	assert.Equal(t, "left/right page   Esc courses", h.lastLine())
	h.press("esc")
	h.press("esc")

	for _, r := range koch.Order {
		h.store.chars[listenCharacters] = append(h.store.chars[listenCharacters], store.CharAnswer{Started: h.now, Char: string(r)})
	}
	h.openCourse(0)
	h.press("right")
	assert.Equal(t, "left/right page   up/down scroll   Esc courses", h.lastLine())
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
		sitting.Level, sitting.Last, sitting.Next = 2, 8, 9
		sitting.Speed, sitting.Noise = timing.Speed{WPM: 59.5, FWPM: 58.5}, store.MaxNoise
		o.sittings = nil
		for d := range trendPoints {
			sitting.Started = h.now.AddDate(0, 0, d-trendPoints+1)
			o.sittings = append(o.sittings, sitting)
		}
		s := newCourseScreen(o, sitting.Course)
		pages := []string{drawn(s)}
		s.take(charAnswersMsg{course: sitting.Course, answers: answers}, h.now)
		pages = append(pages, drawn(s))
		s.page = 1
		for range len(s.characters.characters) {
			pages = append(pages, drawn(s))
			s.move(1)
		}
		for _, p := range pages {
			assert.Equal(t, 80, lipgloss.Width(p), "%v\n%s", sitting.Course, p)
			assert.Equal(t, 23, lipgloss.Height(p), "%v\n%s", sitting.Course, p)
		}
	}
}

func TestASmallWindowSumsUpTheCourse(t *testing.T) {
	for _, size := range smallWindows {
		progress := seen(10, drill.Listen)
		progress.Courses[listenCharacters].Standing.Recent = []bool{true, true, true, false}
		h := newHarness(t, progress)
		h.resize(size[0], size[1])
		h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}
		h.openCourse(0)
		h.fits("course")
		text := strings.Join(strings.Fields(h.view()), " ")
		assert.Contains(t, text, "Listen Characters")
		assert.Contains(t, text, "level 10 of 41")
		assert.Contains(t, text, "last 4: 75%")
		assert.Contains(t, text, "The whole page needs a window of 80 by 24.")
		assert.Contains(t, text, "Esc courses")

		h.resize(fullWidth, fullHeight)
		assert.Contains(t, h.view(), "Trend", "a larger window brings the page back")
	}
}

func TestSpokenCourse(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress = seen(3, drill.Listen)
	h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}
	h.store.chars = map[drill.Course][]store.CharAnswer{listenCharacters: {
		{Started: h.now, Char: "K", Correct: true},
		{Started: h.now, Char: "M", Mistaken: "SK"}, {Started: h.now, Char: "M", Mistaken: "SK"},
		{Started: h.now, Char: "M", Mistaken: "#"}, {Started: h.now, Char: "M", Mistaken: "#"}, {Started: h.now, Char: "M", Mistaken: "#"},
	}}
	h.press("p")
	h.send(current[*overview](h).init()())
	h.press("enter")
	assert.Equal(t, "Listen, characters. Level 3 of 41. 2 characters, weakest first. M, mike, 0 percent of 5 answers. "+
		"Answered instead: no character, 3 times; prosign S K, end of contact, 2 times.", h.said(current[*courseScreen](h).init()()))
	assert.Equal(t, "K, kilo, 100 percent of 1 answer.", h.saidFor("down"))
	assert.Equal(t, "No more characters.", h.saidFor("down"))
	assert.Empty(t, h.saidFor("right"), "the charts stay out")
	assert.Equal(t, "Up or down select. Escape courses. Period says the last line again.", h.saidFor("?"))
	assert.Contains(t, h.saidFor("esc"), "Progress. Listen, characters, level 3 of 41, ")
}

func TestASpokenCourseThatCannotBeRead(t *testing.T) {
	h := newSpokenHarness(t)
	h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}
	h.press("p")
	h.send(current[*overview](h).init()())
	h.press("enter")
	h.store.err = assert.AnError
	assert.Contains(t, h.said(current[*courseScreen](h).init()()), "The answers could not be read: ")
	assert.Empty(t, h.saidFor("down"))
	assert.Equal(t, "Escape courses. Period says the last line again.", h.saidFor("?"))
}
