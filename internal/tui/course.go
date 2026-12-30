package tui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

// coursePages names the pages in the order left and right reach them.
var coursePages = []string{"Trend", "Characters"}

// charAnswersMsg carries the answers of one course from the store.
type charAnswersMsg struct {
	course  drill.Course
	answers []store.CharAnswer
	err     error
}

// courseScreen shows one course over time and character by character.
type courseScreen struct {
	cfg *Config
	// from is the screen Esc returns to, on the row of this course.
	from   *overview
	course drill.Course
	page   int
	// notice stands in for the pages until the answers arrive.
	notice     string
	trend      trend
	characters characterList
}

// newCourseScreen returns the screen of course c, whose sittings are among
// those of from.
func newCourseScreen(from *overview, c drill.Course) *courseScreen {
	return &courseScreen{cfg: from.cfg, from: from, course: c, notice: readingNotice}
}

func (s *courseScreen) init() tea.Cmd {
	db, course := s.cfg.Store, s.course
	return func() tea.Msg {
		answers, err := db.CharAnswers(course)
		return charAnswersMsg{course, answers, err}
	}
}

func (s *courseScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case charAnswersMsg:
		// A course left before its answers arrived leaves them to the next
		// screen, which may hold another course or have its own already.
		if msg.course == s.course && s.notice == readingNotice {
			s.take(msg, s.cfg.Now())
		}
	case tea.KeyPressMsg:
		if repeats(msg, upKey, downKey) {
			return s, nil
		}
		switch {
		case key.Matches(msg, courseKeys.back):
			return s.from, nil
		case key.Matches(msg, courseKeys.previous, courseKeys.next):
			s.page = 1 - s.page
		case s.notice != "":
		case key.Matches(msg, upKey):
			s.move(-1)
		case key.Matches(msg, downKey):
			s.move(1)
		}
	}
	return s, nil
}

// take fills the pages from msg.
func (s *courseScreen) take(msg charAnswersMsg, now time.Time) {
	if msg.err != nil {
		s.notice = readFailure(msg.err)
		return
	}
	s.notice = ""
	var own []store.SittingTotal
	for _, sitting := range s.from.sittings {
		if sitting.Course == s.course {
			own = append(own, sitting)
		}
	}
	s.trend = newTrend(s.course, own, msg.answers, now)
	standing := s.cfg.Progress.Standing(s.course)
	order := standing.Order
	if standing.Level == 0 {
		// The order of My calls holds the characters of the callsigns in use,
		// and the answers may hold those of earlier ones.
		order = koch.Order
	}
	s.characters = newCharacterList(s.course.Skill, order, msg.answers)
}

func (s *courseScreen) move(by int) {
	if s.page == 0 {
		s.trend.turn(by)
	} else {
		s.characters.scroll(by)
	}
}

func (s *courseScreen) view() (string, *tea.Cursor) {
	body, corner, bindings := s.notice, "", []key.Binding{courseKeys.previous}
	switch {
	case s.notice != "":
	case s.page == 0:
		body, corner = s.trend.view(), "by "+s.trend.unit()
		bindings = append(bindings, courseKeys.spans)
	default:
		body, corner = s.characters.view(), "weakest first"
		if s.characters.scrolls() {
			bindings = append(bindings, courseKeys.scroll)
		}
	}
	bindings = append(bindings, courseKeys.back)
	name := s.course.Skill.Label() + " " + s.course.Material.Label()
	if s.cfg.compact() {
		summary := s.notice
		if summary == "" {
			summary = courseLine(s.cfg, s.course, s.cfg.Progress.Standing(s.course))
		}
		return smallPage(s.cfg, name, summary, courseKeys.back), nil
	}
	title := tabs(name, coursePages, s.page)
	gap := strings.Repeat(" ", max(0, pageWidth-lipgloss.Width(title)-lipgloss.Width(corner)))
	return page(title+gap+dimStyle.Render(corner), body, bindings...), nil
}
