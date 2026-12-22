package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

// chartLines returns the rows of the chart of points, without styles.
func chartLines(points []stats.Point) []string {
	return strings.Split(trimRight(ansi.Strip(accuracyChart(points))), "\n")
}

func TestTrendTable(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	first, second := sitting(listenCharacters, now.AddDate(0, 0, -14)), sitting(listenCharacters, now)
	first.Speed, first.Last, first.Next = timing.Speed{WPM: 20, FWPM: 12}, 3, 4
	second.Speed, second.Noise, second.Level, second.Last, second.Next = timing.Speed{WPM: 20}, 0.5, 4, 4, 5
	answers := []store.CharAnswer{{Started: first.Started, Char: "K"}}
	answers[0].Correct, answers[0].Response = true, 1449*time.Millisecond

	tr := newTrend(listenCharacters, []store.SittingTotal{first, second}, answers, now)

	assert.Equal(t, "week", tr.unit())
	assert.Equal(t, strings.Join([]string{
		"week of   12 Oct 19 Oct 26 Oct  2 Nov  9 Nov 16 Nov 23 Nov 30 Nov  7 Dec 14 Dec",
		"answers        ·      ·      ·      ·      ·      ·      ·     50      ·     50",
		"right          ·      ·      ·      ·      ·      ·      ·    80%      ·    80%",
		"response       ·      ·      ·      ·      ·      ·      ·  1.4 s      ·      -",
		"speed          ·      ·      ·      ·      ·      ·      ·  20/12      ·     20",
		"noise          ·      ·      ·      ·      ·      ·      ·    off      ·    50%",
		"level          ·      ·      ·      ·      ·      ·      ·      4      ·      5",
		"Sessions to unlock each of the last 3 characters: 1 1 1",
	}, "\n"), strings.Join(strings.Split(trimRight(ansi.Strip(tr.view())), "\n")[chartRows:], "\n"))
}

func TestTrendLeavesOutRowsACourseLacks(t *testing.T) {
	rows := func(c drill.Course) string {
		s := sitting(c, testutil.T0)
		if c.Material == drill.MyCalls {
			s.Level, s.Last, s.Next = 0, 0, 0
		}
		tr := newTrend(c, []store.SittingTotal{s}, []store.CharAnswer{{Started: testutil.T0, Char: "K"}}, testutil.T0)
		return tr.view()
	}
	calls := rows(listenMyCalls)
	assert.NotContains(t, calls, "level")
	assert.NotContains(t, calls, "response", "nothing is timed")
	assert.Contains(t, calls, "noise")

	for _, skill := range []drill.Skill{drill.Read, drill.Flash, drill.Send} {
		assert.NotContains(t, rows(drill.Course{Skill: skill, Material: drill.Characters}), "noise")
	}
	send := rows(sendCharacters)
	assert.Contains(t, send, "level")
	assert.NotContains(t, send, "Sessions to unlock")
}

func TestTrendWithoutAnswersInItsSpans(t *testing.T) {
	old := sitting(listenCharacters, testutil.T0.AddDate(-2, 0, 0))
	tr := newTrend(listenCharacters, []store.SittingTotal{old}, nil, testutil.T0)

	assert.Equal(t, "No answers in the last 10 months.", tr.view())
	tr.turn(1)
	assert.Equal(t, "No answers in the last 10 days.", tr.view())
}

func TestTrendTurnsItsSpans(t *testing.T) {
	tr := newTrend(listenCharacters, []store.SittingTotal{sitting(listenCharacters, testutil.T0)}, nil, testutil.T0)
	var units []string
	for range 4 {
		units = append(units, tr.unit())
		assert.Contains(t, tr.view(), spans[tr.span].heading)
		tr.turn(1)
	}
	assert.Equal(t, []string{"day", "week", "month", "day"}, units)
	tr.turn(-2)
	assert.Equal(t, "month", tr.unit())
}

func TestAccuracyChartPutsPointsOnTheirLabels(t *testing.T) {
	for _, tc := range []struct {
		right int
		label string
	}{{100, "100%"}, {90, "90%"}, {70, "70%"}, {50, "50%"}, {40, "40%"}, {0, "0%"}} {
		points := make([]stats.Point, trendPoints)
		points[3] = stats.Point{Answers: 100, Right: tc.right}

		for _, line := range chartLines(points) {
			label, row, _ := strings.Cut(line, "│")
			goal := strings.TrimSpace(label) == "90%"
			if strings.TrimSpace(label) == tc.label {
				assert.NotEmpty(t, row, "%d%%", tc.right)
				cell := []rune(row)[columnWidth*3+5]
				assert.NotEqual(t, ' ', cell, "%d%%", tc.right)
			} else if !goal {
				assert.Empty(t, row, "%d%% also draws at %q", tc.right, label)
			}
		}
	}
}

func TestAccuracyChartBreaksAtAGap(t *testing.T) {
	at := func(right int) stats.Point { return stats.Point{Answers: 100, Right: right} }
	points := []stats.Point{at(70), at(70), {}, at(70), {}, {}, {}, {}, {}, at(70)}

	row := []rune(strings.SplitAfter(chartLines(points)[6], "│")[1])

	var drawn []int
	for i, r := range row {
		if r != ' ' {
			drawn = append(drawn, i)
		}
	}
	assert.Equal(t, []int{5, 6, 7, 8, 9, 10, 11, 12, 26, 68}, drawn)
}

func TestResponseTime(t *testing.T) {
	for d, want := range map[time.Duration]string{0: "-", 640 * time.Millisecond: "0.6 s", 99900 * time.Millisecond: "99.9 s",
		99960 * time.Millisecond: "2 min", time.Hour: "60 min"} {
		assert.Equal(t, want, responseTime(d))
	}
}

func TestSessionsLine(t *testing.T) {
	assert.Empty(t, sessionsLine(nil))
	assert.Equal(t, "Sessions to unlock the last character: 4", sessionsLine([]int{4}))
	assert.Equal(t, "Sessions to unlock each of the last 2 characters: 4 13", sessionsLine([]int{4, 13}))
}
