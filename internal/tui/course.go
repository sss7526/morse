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
			s.sayCourse()
		}
	case tea.KeyPressMsg:
		if repeats(msg, upKey, downKey) {
			return s, nil
		}
		switch {
		case key.Matches(msg, courseKeys.back):
			return s.from, nil
		case s.cfg.speaks():
			s.sayNext(msg)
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

// sayCourse says where the course stands and its weakest character.
func (s *courseScreen) sayCourse() {
	s.cfg.say(s.course.Skill.Label() + ", " + s.course.Material.Name())
	if s.notice != "" {
		s.cfg.say(s.notice)
		return
	}
	s.cfg.say(spokenCourse(s.cfg, s.course))
	if n := len(s.characters.characters); n > 0 {
		s.cfg.say(count(n, "character")+", weakest first", s.characters.spokenRow())
	}
}

// sayNext says the character that an arrow key moves to.
func (s *courseScreen) sayNext(press tea.KeyPressMsg) {
	by := 0
	switch {
	case key.Matches(press, upKey):
		by = -1
	case key.Matches(press, downKey):
		by = 1
	}
	if by == 0 || len(s.characters.characters) == 0 {
		return
	}
	if !s.characters.move(by) {
		s.cfg.say("No more characters")
		return
	}
	s.cfg.say(s.characters.spokenRow())
}

func (s *courseScreen) help() []key.Binding {
	if s.cfg.speaks() {
		if len(s.characters.characters) == 0 {
			return []key.Binding{courseKeys.back}
		}
		return []key.Binding{upKey, courseKeys.back}
	}
	bindings := []key.Binding{courseKeys.previous}
	switch {
	case s.notice != "":
	case s.page == 0:
		bindings = append(bindings, courseKeys.spans)
	case s.characters.scrolls():
		bindings = append(bindings, courseKeys.scroll)
	}
	return append(bindings, courseKeys.back)
}

func (s *courseScreen) view() (string, *tea.Cursor) {
	body, corner := s.notice, ""
	switch {
	case s.notice != "":
	case s.page == 0:
		body, corner = s.trend.view(), "by "+s.trend.unit()
	default:
		body, corner = s.characters.view(), "weakest first"
	}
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
	return page(title+gap+dimStyle.Render(corner), body, s.help()...), nil
}
