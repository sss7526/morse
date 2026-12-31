package tui

import (
	"strings"
	"testing"
	"time"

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

// resultsRows renders the results of sum and returns the screen's lines,
// trimmed and without styling.
func resultsRows(cfg *Config, sum drill.Summary) []string {
	var rows []string
	for line := range strings.SplitSeq(ansi.Strip(drawn(newResults(cfg, sum, ""))), "\n") {
		rows = append(rows, strings.TrimSpace(line))
	}
	return rows
}

func TestResultsFollowTheSummarysCourse(t *testing.T) {
	h := newHarness(t, nil)
	standing := koch.Standing{Order: koch.Order, Level: 2}
	read := drill.Summary{Course: readCharacters, Answers: 10, Correct: 9, MeanResponse: 800 * ms, Standing: standing}
	view := ansi.Strip(drawn(newResults(h.cfg, read, "")))
	assert.Contains(t, view, "Read session")
	assert.Contains(t, view, "mean response 0.80 s after the pattern appeared")

	groups := drill.Summary{Course: sendGroups, Answers: 50, Correct: 45, Items: 10, FullItems: 7, Standing: standing}
	view = ansi.Strip(drawn(newResults(h.cfg, groups, "")))
	assert.Contains(t, view, "Send · Groups session")
	assert.Contains(t, view, "10 groups, 7 keyed without an error")

	words := drill.Summary{Course: listenWords, Answers: 20, Correct: 18, Items: 20, FullItems: 18, Standing: standing}
	view = ansi.Strip(drawn(newResults(h.cfg, words, "")))
	assert.Contains(t, view, "20 words, 18 copied right (90%)")
	assert.NotContains(t, view, "without an error", "each word is one answer, so the first line counts the items")
}

func TestResultsCountLateAnswers(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Course: listenCharacters, Answers: 50, Correct: 43, Late: 4, Standing: koch.Standing{Order: koch.Order, Level: 2}}
	assert.Contains(t, resultsRows(h.cfg, sum), "50 answers, 43 correct (86%), 4 too late")
	sum.Late = 0
	assert.Contains(t, resultsRows(h.cfg, sum), "50 answers, 43 correct (86%)")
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

func TestResultsReturnToTheirSkillsRow(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.start(sendCharacters)
	h.press("esc")
	h.press("esc")
	current[*results](h)

	h.press("enter")

	assert.Equal(t, drill.Send, menuItems[current[*menu](h).selected].skill)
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

func TestResultsCountPhrases(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Course: listenPhrases, Answers: 52, Correct: 47, Items: 13, FullItems: 9}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 26}

	rows := resultsRows(h.cfg, sum)

	assert.Contains(t, rows, "Listen · Phrases session")
	assert.Contains(t, rows, "52 words, 47 copied right (90%)")
	assert.Contains(t, rows, "13 phrases, 9 copied without an error")
}

func TestResultsFitPhrases(t *testing.T) {
	h := newHarness(t, nil)
	var chars []drill.CharSummary
	for _, r := range h.cfg.Progress.Standing(listenPhrases).Order {
		chars = append(chars, drill.CharSummary{Text: string(r), Answers: 50, Correct: 40})
	}
	require.Len(t, chars, 42)
	sum := drill.Summary{Course: listenPhrases, Answers: 500, Correct: 480, Items: 120, FullItems: 100, Chars: chars, Unlocked: []rune{code.BK}}
	sum.Standing = h.cfg.Progress.Standing(listenPhrases)

	lines := strings.Split(ansi.Strip(drawn(newResults(h.cfg, sum, ""))), "\n")

	assert.LessOrEqual(t, len(lines), 24)
	for _, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestResultsNameWhereResponseStarts(t *testing.T) {
	assert.Equal(t, "after the character ended", responseFrom(drill.Listen))
	assert.Equal(t, "after the character ended", responseFrom(drill.Flash))
	assert.Equal(t, "after the pattern appeared", responseFrom(drill.Read))
	assert.Equal(t, "from the character appearing to the first key press", responseFrom(drill.Send))
}

func TestResultsFitEveryCharacter(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Course: listenCharacters, Answers: 500, Correct: 480, Chars: everyCharacter(), Unlocked: []rune("0X")}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 41}

	lines := strings.Split(ansi.Strip(drawn(newResults(h.cfg, sum, ""))), "\n")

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
	sum := drill.Summary{Course: listenProsigns, Answers: 550, Correct: 495, Chars: chars, Unlocked: []rune{code.SOS}}
	sum.Standing = koch.Standing{Order: koch.Prosigns, Level: 11}

	rows := resultsRows(h.cfg, sum)
	assert.Contains(t, rows, "AR   ████████████████████  50/50", "labels pad to SOS's width")
	assert.Contains(t, rows, "SOS  ████████████████░░░░  40/50")
	assert.Contains(t, rows, "Unlocked SOS")
	assert.Contains(t, rows, "level 11 of 11  … AS SN CL HH CT SOS  (course complete)")
}

func TestResultsBalanceTheColumns(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Course: listenCharacters, Answers: 50, Correct: 40, Chars: everyCharacter()[:charRows+1]}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 15}

	rows := resultsRows(h.cfg, sum)

	assert.Contains(t, rows, "K  ██████████  50/50    P  ████████░░  42/50", "15 characters split 8 and 7")
	assert.Contains(t, rows, "A  ████████░░  43/50")
}

func TestResultsOneColumnKeepsLongBars(t *testing.T) {
	h := newHarness(t, nil)
	sum := drill.Summary{Course: listenCharacters, Answers: 50, Correct: 40, Chars: everyCharacter()[:charRows]}
	sum.Standing = koch.Standing{Order: koch.Order, Level: 14}

	rows := resultsRows(h.cfg, sum)

	assert.Contains(t, rows, "K  ████████████████████  50/50")
	assert.Contains(t, rows, ".  ██████████████░░░░░░  37/50", "the 14th character keeps one column")
}

func TestPluralsMatchEveryNoun(t *testing.T) {
	nouns := []string{"contact"}
	for _, m := range drill.Offers(drill.Listen) {
		nouns = append(nouns, m.Counts())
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

func TestResultsScrollInASmallWindow(t *testing.T) {
	for _, size := range smallWindows {
		h := newHarness(t, nil)
		h.resize(size[0], size[1])
		sum := drill.Summary{Course: sendCharacters, Answers: 2100, Correct: 1200, MeanResponse: 800 * ms, Chars: everyCharacter(),
			Unlocked: []rune{'K'}, Standing: koch.Standing{Order: koch.Order, Level: 41}}
		h.app.current = newResults(h.cfg, sum, "progress not saved: disk full")

		seen := ""
		for range 40 {
			h.fits("results")
			assert.Contains(t, h.view(), "Enter menu   Q quit")
			seen += h.view() + "\n"
			h.press("down")
		}
		for _, want := range []string{"Send session", "2100 answers, 1200 correct", "Unlocked K", "progress not saved: disk full", "K 50/50"} {
			assert.Contains(t, seen, want)
		}
		h.press("up")
		if size[1] == minHeight {
			assert.NotContains(t, h.view(), "K 50/50", "up moves at once from the end")
			assert.Contains(t, h.view(), "up/down scroll")
		}
	}
}

func TestCharScoresStartWithTheWeakest(t *testing.T) {
	scores := charScores([]drill.CharSummary{{Text: "K", Answers: 4, Correct: 4}, {Text: "M", Answers: 10, Correct: 3}, {Text: "U", Answers: 2, Correct: 1}})
	assert.Equal(t, "M 3/10,U 1/2,K 4/4", ansi.Strip(strings.Join(scores, ",")))
}

func TestSpokenResults(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress = seen(3, drill.Listen)
	h.app.current = newResults(h.cfg, drill.Summary{
		Course: listenCharacters, Answers: 20, Correct: 15, Late: 2, MeanResponse: 1200 * time.Millisecond, Unlocked: []rune{'U'},
		Chars: []drill.CharSummary{{Text: "K", Answers: 10, Correct: 8}, {Text: "M", Answers: 5, Correct: 5}, {Text: "U", Answers: 5, Correct: 2}},
	}, "Progress not saved: disk full")
	h.app.Init()

	assert.Equal(t, "Session over. 20 answers, 15 correct, 75 percent, 2 too late. Mean response 1.20 seconds after the character ended. "+
		"Unlocked U, uniform. Level 3 of 41. Progress not saved: disk full. 2 characters under 90 percent, Down says each. Enter opens the menu.",
		h.lines[len(h.lines)-1])
	assert.Equal(t, "No more characters.", h.saidFor("up"))
	assert.Equal(t, "U, uniform, 2 of 5 right.", h.saidFor("down"))
	assert.Equal(t, "K, kilo, 8 of 10 right.", h.saidFor("down"))
	assert.Equal(t, "No more characters.", h.saidFor("down"))
	assert.Equal(t, "U, uniform, 2 of 5 right.", h.saidFor("up"))
	assert.Equal(t, "Up or down select. Enter menu. Q quit. Period says the last line again.", h.saidFor("?"))
}

func TestSpokenResultsWithoutWeakCharacters(t *testing.T) {
	h := newSpokenHarness(t)
	h.app.current = newResults(h.cfg, drill.Summary{Course: listenWords, Answers: 9, Correct: 9, Items: 9, FullItems: 9}, "")
	h.app.Init()
	assert.Contains(t, h.lines[len(h.lines)-1], "Session over. 9 words, 9 copied right, 100 percent. ")
	assert.Empty(t, h.saidFor("down"))
	assert.Equal(t, "Enter menu. Q quit. Period says the last line again.", h.saidFor("?"))
}
