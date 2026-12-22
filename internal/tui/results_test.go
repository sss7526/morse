package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

// everyCharacter returns a summary row for each character of the course
// order, each with fewer right than the one before.
func everyCharacter() []drill.CharSummary {
	var chars []drill.CharSummary
	for i, r := range koch.Order {
		chars = append(chars, drill.CharSummary{Text: string(r), Answers: 50, Correct: 50 - i})
	}
	return chars
}

// resultsRows renders the results of sum on material m and returns the
// screen's lines, trimmed and without styling.
func resultsRows(cfg *Config, sum drill.Summary, m drill.Material) []string {
	var rows []string
	for line := range strings.SplitSeq(ansi.Strip(newResults(cfg, sum, m, "").view()), "\n") {
		rows = append(rows, strings.TrimSpace(line))
	}
	return rows
}

func TestResultsFollowTheSummarysMode(t *testing.T) {
	h := newHarness(t, nil)
	standing := koch.Standing{Order: koch.Order, Level: 2}
	read := drill.Summary{Kind: drill.Read, Answers: 10, Correct: 9, MeanResponse: 800 * ms, Standing: standing}
	view := ansi.Strip(newResults(h.cfg, read, drill.Characters, "").view())
	assert.Contains(t, view, "Read session")
	assert.Contains(t, view, "mean response 0.80 s after the pattern appeared")

	groups := drill.Summary{Kind: drill.Send, Answers: 50, Correct: 45, Items: 10, FullItems: 7, Standing: standing}
	view = ansi.Strip(newResults(h.cfg, groups, drill.Groups, "").view())
	assert.Contains(t, view, "Send · Groups session")
	assert.Contains(t, view, "10 groups, 7 keyed without an error")
}

func TestResultsReadTheirOwnCourse(t *testing.T) {
	h := newHarness(t, seen(5, drill.Read))
	h.press("l")
	h.advance()
	h.press("esc")
	h.press("esc")

	current[*results](h)
	assert.Contains(t, h.view(), "level 2 of 41  K M  (not started)", "Read's answers start no Listen course")
}

func TestResultsReturnToTheirModesRow(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.start(sendCharacters)
	h.press("esc")
	h.press("esc")
	current[*results](h)

	h.press("enter")

	assert.Equal(t, drill.Send, menuItems[current[*menu](h).selected].kind)
}

func TestMyCallsResults(t *testing.T) {
	h := newHarness(t, seenCourses(41, listenCharacters))
	h.cfg.Settings.Callsign = "W1XYZ"
	h.cfg.Settings.Session = 1
	d := h.start(listenMyCalls)
	require.Equal(t, phasePrompt, d.phase)
	h.typeText("W1XYZ")
	h.ended()
	h.press("enter")

	h.nextItem()

	current[*results](h)
	view := h.view()
	assert.Contains(t, view, "Listen · My calls session")
	assert.Contains(t, view, "1 callsign, 1 copied right (100%)")
	assert.Contains(t, view, "W1XYZ  (last 1: 100%)")
	assert.NotContains(t, view, "level")
}

func TestResultsNameWhereResponseStarts(t *testing.T) {
	assert.Equal(t, "after the character ended", responseFrom(drill.Listen))
	assert.Equal(t, "after the character ended", responseFrom(drill.Flash))
	assert.Equal(t, "after the pattern appeared", responseFrom(drill.Read))
	assert.Equal(t, "from the character appearing to the first key press", responseFrom(drill.Send))
}

func TestResultsFitEveryCharacter(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Kind: drill.Listen, Answers: 500, Correct: 480, Chars: everyCharacter(), Unlocked: []rune("0X")}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 41}

	lines := strings.Split(ansi.Strip(newResults(h.cfg, sum, drill.Characters, "").view()), "\n")

	assert.LessOrEqual(t, len(lines), 24)
	var rows []string
	for _, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
		rows = append(rows, strings.TrimSpace(line))
	}
	assert.Contains(t, rows, "K  ██████████  50/50    J  ███████░░░  36/50    H  ████░░░░░░  22/50")
	assert.Contains(t, rows, ".  ███████░░░  37/50    2  ████░░░░░░  23/50", "three columns of 14, 14 and 13")
	assert.Contains(t, rows, "Unlocked 0 X")
}

func TestResultsPadProsigns(t *testing.T) {
	h := newHarness(t, nil)
	var chars []drill.CharSummary
	for i, r := range []rune(koch.Prosigns) {
		chars = append(chars, drill.CharSummary{Text: string(r), Answers: 50, Correct: 50 - i})
	}
	sum := drill.Summary{Kind: drill.Listen, Answers: 550, Correct: 495, Chars: chars, Unlocked: []rune{code.SOS}}
	sum.Standing = koch.Standing{Order: koch.Prosigns, Level: 11}

	rows := resultsRows(h.cfg, sum, drill.Prosigns)
	assert.Contains(t, rows, "AR   ████████████████████  50/50", "labels pad to SOS's width")
	assert.Contains(t, rows, "SOS  ████████████████░░░░  40/50")
	assert.Contains(t, rows, "Unlocked SOS")
	assert.Contains(t, rows, "level 11 of 11  … AS SN CL HH CT SOS  (course complete)")
}

func TestResultsBalanceTheColumns(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Kind: drill.Listen, Answers: 50, Correct: 40, Chars: everyCharacter()[:charRows+1]}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 15}

	rows := resultsRows(h.cfg, sum, drill.Characters)

	assert.Contains(t, rows, "K  ██████████  50/50    P  ████████░░  42/50", "15 characters split 8 and 7")
	assert.Contains(t, rows, "A  ████████░░  43/50")
}

func TestResultsOneColumnKeepsLongBars(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Kind: drill.Listen, Answers: 50, Correct: 40, Chars: everyCharacter()[:charRows]}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 14}

	rows := resultsRows(h.cfg, sum, drill.Characters)

	assert.Contains(t, rows, "K  ████████████████████  50/50")
	assert.Contains(t, rows, ".  ██████████████░░░░░░  37/50", "the 14th character keeps one column")
}

func TestPluralsMatchEveryNoun(t *testing.T) {
	nouns := []string{"answer", "group", "contact"}
	for _, m := range drill.Offers(drill.Listen) {
		if n := m.Noun(); n != "" {
			nouns = append(nouns, n)
		}
	}
	for _, n := range nouns {
		assert.Equal(t, "1 "+n, count(1, n))
		assert.Equal(t, "2 "+n+"s", count(2, n))
	}
	assert.Equal(t, "1200 answers", count(1200, "answer"), "the number stays plain, as the drill header writes it")
}

func TestPercent(t *testing.T) {
	assert.Equal(t, "-", percent(0, 0))
	assert.Equal(t, "66%", percent(2, 3), "it rounds down")
	assert.Equal(t, "100%", percent(5, 5))
}
