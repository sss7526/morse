package tui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/store"
)

// The chart draws trendPoints points over a table with a column for each.
// Each second one of its chartRows rows has a label, and so has the goal.
const (
	trendPoints = 10
	columnWidth = 7
	chartWidth  = trendPoints * columnWidth
	chartRows   = 11
)

// finishedLevels is how many finished levels the sessions line covers.
const finishedLevels = 5

// noPoint fills the cells of a span without answers.
const noPoint = "·"

// spans describes each span: its name, its column heading and its date
// format.
var spans = []struct{ unit, heading, layout string }{
	stats.Days:   {"day", "day", "2 Jan"},
	stats.Weeks:  {"week", "week of", "2 Jan"},
	stats.Months: {"month", "month", "Jan"},
}

// trend is a course over its last trendPoints days, weeks or months.
type trend struct {
	course   drill.Course
	sittings []store.SittingTotal
	answers  []store.CharAnswer
	now      time.Time
	// timed is set in a course whose answers have response times.
	timed  bool
	span   stats.Span
	points []stats.Point
}

func newTrend(c drill.Course, sittings []store.SittingTotal, answers []store.CharAnswer, now time.Time) trend {
	t := trend{course: c, sittings: sittings, answers: answers, now: now, span: stats.SpanFor(sittings, trendPoints, now)}
	for _, a := range answers {
		t.timed = t.timed || a.Response > 0
	}
	t.turn(0)
	return t
}

// turn shows the span by steps away.
func (t *trend) turn(by int) {
	t.span = stats.Span((int(t.span) + by + len(spans)) % len(spans))
	t.points = stats.Trend(t.sittings, t.answers, t.span, trendPoints, t.now)
}

func (t *trend) unit() string { return spans[t.span].unit }

func (t *trend) view() string {
	span := spans[t.span]
	if !slices.ContainsFunc(t.points, func(p stats.Point) bool { return p.Answers > 0 }) {
		return fmt.Sprintf("No answers in the last %d %ss.", trendPoints, span.unit)
	}
	var heading strings.Builder
	fmt.Fprintf(&heading, "%-9s", span.heading)
	for _, p := range t.points {
		fmt.Fprintf(&heading, "%*s", columnWidth, p.From.Format(span.layout))
	}
	lines := []string{accuracyChart(t.points), dimStyle.Render(heading.String())}
	row := func(label string, value func(stats.Point) string) {
		var line strings.Builder
		fmt.Fprintf(&line, "%-9s", label)
		for _, p := range t.points {
			cell := noPoint
			if p.Answers > 0 {
				cell = value(p)
			}
			fmt.Fprintf(&line, "%*s", columnWidth, cell)
		}
		lines = append(lines, line.String())
	}
	row("answers", func(p stats.Point) string { return fmt.Sprint(p.Answers) })
	row("right", func(p stats.Point) string { return percent(p.Right, p.Answers) })
	if t.timed {
		row("response", func(p stats.Point) string { return responseTime(p.Response) })
	}
	row("speed", func(p stats.Point) string {
		if p.Speed.Farnsworth() {
			return fmt.Sprintf("%.0f/%.0f", p.Speed.WPM, p.Speed.FWPM)
		}
		return fmt.Sprintf("%.0f", p.Speed.WPM)
	})
	if t.course.Skill == drill.Listen {
		row("noise", func(p stats.Point) string { return noiseText(p.Noise) })
	}
	if t.sittings[len(t.sittings)-1].Next > 0 {
		row("level", func(p stats.Point) string { return fmt.Sprint(p.Level) })
	}
	if line := sessionsLine(stats.SessionsPerLevel(t.sittings, finishedLevels)); line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// accuracyChart draws the share of right answers at each of points, with a
// line at the share that unlocks a character. It runs from 50%, or from 0%
// when a point is lower.
func accuracyChart(points []stats.Point) string {
	low := 50.0
	for _, p := range points {
		if p.Answers > 0 && accuracy(p) < low {
			low = 0
		}
	}
	chart := linechart.New(chartWidth, chartRows, 0, chartWidth-1, low, 100, linechart.WithXYSteps(0, 0))
	goal := float64(koch.PassPercent)
	chart.DrawBrailleLineWithStyle(canvas.Float64Point{X: 0, Y: goal}, canvas.Float64Point{X: chartWidth - 1, Y: goal}, dimStyle)
	at := func(i int) canvas.Float64Point {
		// The middle of the figures under it, which end at the column's edge.
		return canvas.Float64Point{X: float64(columnWidth*i + columnWidth - 2), Y: accuracy(points[i])}
	}
	for i, p := range points {
		if p.Answers == 0 {
			continue
		}
		// The line from the point before, or a dot after a gap.
		from := i
		if i > 0 && points[i-1].Answers > 0 {
			from = i - 1
		}
		chart.DrawBrailleLineWithStyle(at(from), at(i), goodStyle)
	}

	rows := strings.Split(chart.View(), "\n")
	for i, row := range rows {
		label := ""
		if value := 100 - (100-low)*float64(i)/(chartRows-1); i%2 == 0 || value == goal {
			label = fmt.Sprintf("%.0f%%", value)
		}
		rows[i] = dimStyle.Render(fmt.Sprintf("%7s │", label)) + row
	}
	return strings.Join(rows, "\n")
}

// accuracy returns the percentage of p's answers that are right.
func accuracy(p stats.Point) float64 { return 100 * float64(p.Right) / float64(p.Answers) }

// responseTime writes a median response time, from 100 seconds on in minutes,
// or a dash when none is timed.
func responseTime(d time.Duration) string {
	if d == 0 {
		return "-"
	}
	if tenths := math.Round(d.Seconds() * 10); tenths < 1000 {
		return fmt.Sprintf("%.1f s", tenths/10)
	}
	return fmt.Sprintf("%.0f min", d.Minutes())
}

// sessionsLine names the sittings the last finished levels took, "" for no
// level.
func sessionsLine(took []int) string {
	switch len(took) {
	case 0:
		return ""
	case 1:
		return fmt.Sprintf("Sessions to unlock the last character: %d", took[0])
	}
	return fmt.Sprintf("Sessions to unlock each of the last %d characters: %s", len(took), strings.Trim(fmt.Sprint(took), "[]"))
}
