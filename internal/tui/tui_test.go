package tui

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

// callsignAt24 matches a callsign spelled with the first 24 characters of
// the callsign order.
const callsignAt24 = `^[KMURESNAPTLWIJZFOYVGQ]{1,2}[59][KMURESNAPTLWIJZFOYVGQ]{1,3}(/[PM])?$`

// messagesOf runs cmd, and each command of a batch, and returns their
// messages.
func messagesOf(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var out []tea.Msg
		for _, c := range batch {
			out = append(out, messagesOf(c)...)
		}
		return out
	}
	return []tea.Msg{msg}
}

func TestTheFirstMenuShowsTheNotice(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Notice = "first warning\nsecond warning"
	h.app = New(h.cfg)

	assert.Contains(t, h.view(), "first warning")
	assert.Contains(t, h.view(), "second warning")

	h.press("o")
	h.press("esc")
	require.IsType(t, &menu{}, h.app.current)
	assert.NotContains(t, h.view(), "first warning", "a later menu leaves the notice out")
}

func TestAppShowsANewerRelease(t *testing.T) {
	h := newHarness(t, nil)
	calls := 0
	h.cfg.NewerRelease = func() string { calls++; return "v9.0.0" }
	h.cfg.ReleasePage = "https://github.com/sss7526/morse/releases/latest"

	cmd := h.app.Init()
	assert.Zero(t, calls, "Init leaves the request to its command, off the update loop")
	msgs := messagesOf(cmd)

	assert.Equal(t, 1, calls)
	require.Contains(t, msgs, releaseMsg("v9.0.0"))
	h.send(releaseMsg("v9.0.0"))
	assert.Equal(t, "v9.0.0", h.cfg.newerVersion)
	view := h.view()
	assert.Contains(t, view, "morse v9.0.0 is out: https://github.com/sss7526/morse/releases/latest")
	for line := range strings.SplitSeq(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestAppNoNewerRelease(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.NewerRelease = func() string { return "" }

	for _, msg := range messagesOf(h.app.Init()) {
		h.send(msg)
	}

	assert.NotContains(t, h.view(), "is out")
}

func TestAppSkipsTheCheckWhenOff(t *testing.T) {
	h := newHarness(t, nil)
	calls := 0
	h.cfg.NewerRelease = func() string { calls++; return "v9.0.0" }
	h.cfg.Settings.UpdateCheck = false

	msgs := messagesOf(h.app.Init())

	assert.NotContains(t, msgs, releaseMsg("v9.0.0"))
	assert.Zero(t, calls)
}

func TestAppWithoutAChecker(t *testing.T) {
	h := newHarness(t, nil)

	assert.Empty(t, messagesOf(h.app.Init()))
}

func TestCtrlCQuitsFromDrill(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)

	cmd := h.press("ctrl+c")

	require.NotNil(t, cmd)
	assert.Equal(t, tea.Quit(), cmd())
}

func TestReleaseEventMarksReleasesSupported(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.releases = false
	h.send(tea.KeyboardEnhancementsMsg{Flags: 1})
	assert.False(t, h.cfg.releases, "disambiguation alone reports no releases")
	h.release("x")
	assert.True(t, h.cfg.releases)
}

func TestNoteReleases(t *testing.T) {
	press, release := tea.KeyPressMsg{Code: 'a', Text: "a"}, tea.KeyReleaseMsg{Code: 'a', Text: "a"}
	assert.False(t, noteReleases(false, press))
	assert.True(t, noteReleases(false, release))
	assert.True(t, noteReleases(true, press), "a release seen once stays seen")
	assert.True(t, noteReleases(false, tea.KeyboardEnhancementsMsg{Flags: 3}), "flags 3 report event types")
	assert.False(t, noteReleases(false, tea.KeyboardEnhancementsMsg{Flags: 1}))
	assert.True(t, noteReleases(true, tea.KeyboardEnhancementsMsg{Flags: 1}), "a reply without event types keeps a release seen before it")
}

func TestSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seen(3, drill.Read))
	h.cfg.Settings.Session = 3
	d := h.start(readCharacters)
	for range 3 {
		assert.Contains(t, h.view(), bars(d.spans, d.durations))
		h.press(d.prompt.Word[0].Text)
		h.advance()
	}

	r := current[*results](h)
	assert.Equal(t, 3, r.summary.Correct)
	assert.Contains(t, h.view(), "3 answers, 3 correct (100%)")
	assert.Empty(t, h.sound.plays, "read drills play no sound")
}

func TestLevelSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	progress := seen(2, drill.Listen)
	testutil.Fill(&progress.Modes["listen"].Course, koch.Window-1)
	h := newHarness(t, progress)
	h.cfg.Save = func(f *store.File) error { return store.Save(path, f) }
	h.start(listenCharacters)
	h.press(current[*drillScreen](h).prompt.Word[0].Text)

	loaded, err := store.Load(path)
	require.NoError(t, err)
	restarted := newHarness(t, loaded)

	assert.Contains(t, restarted.view(), "level 3 of 41  K M U")
}

func TestGroupsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	h.cfg.Settings.Session = 10
	d := h.start(listenGroups)
	h.typeText(d.prompt.Word.Text())
	for range 2 {
		h.ended()
		h.press("enter")
		h.advance()
	}

	r := current[*results](h)
	view := h.view()
	assert.Contains(t, view, "Listen · Groups session")
	assert.Contains(t, view, "10 answers, 5 correct (50%)")
	assert.Contains(t, view, "2 groups, 1 copied without an error")
	assert.NotContains(t, view, "mean response")
	assert.Equal(t, 2, r.summary.Items)
}

func TestFlashGroupsRun(t *testing.T) {
	h := newHarness(t, seenCourses(4, flashCharacters, flashGroups))
	h.mute()
	d := h.start(flashGroups)
	group := d.prompt.Word.Text()
	require.Len(t, group, drill.GroupLength)
	spans := timing.Timeline([]code.Word{d.prompt.Word}, d.durations)
	edges := lampEdges(h, 0)
	require.Len(t, edges, len(spans)+1, "an edge per span, then the lamp goes dark")
	lit := 0
	for _, e := range edges {
		if e.msg.(lampMsg).lit {
			lit++
		}
	}
	elements := 0
	for _, sym := range d.prompt.Word {
		elements += len(sym.Pattern)
	}
	assert.Equal(t, elements, lit, "the lamp lights once per element of the five characters")
	_, end, ok := lastTick[endedMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(timing.Total(spans)), end, "the lamp keys the group as one timeline")

	view := h.view()
	assert.Contains(t, view, "Flash · Groups")
	assert.Contains(t, view, "type the group you see")
	assert.Contains(t, view, "Enter submit   Backspace delete   Tab replay   Esc pause")
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	lampRow, _, _ := strings.Cut(ansi.Strip(lamp(d.lit)), "\n")
	assert.Less(t, lineOf(t, box, lampRow), lineOf(t, box, "· · · · ·"), "the lamp sits above the cells")

	h.typeText(group)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase, "Enter waits for the lamp to finish")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, slices.Repeat([]bool{true}, drill.GroupLength), progress.Modes["flash:groups"].Course.Recent)
	assert.Empty(t, progress.Modes["flash"].Course.Recent)
	assert.Contains(t, h.view(), "5 of 5 right")
	next, due, ok := lastTick[nextMsg](h)
	require.True(t, ok, "the feedback moves on by itself")
	assert.Equal(t, d.token, next.token)
	assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due)
}

func TestFlashGroupsSessionRunsToResults(t *testing.T) {
	progress := seenCourses(2, flashCharacters, flashGroups)
	h := newHarness(t, progress)
	h.mute()
	h.cfg.Settings.Session = 10
	d := h.start(flashGroups)
	h.typeText(d.prompt.Word.Text())
	for range 2 {
		h.ended()
		h.press("enter")
		h.advance()
	}

	r := current[*results](h)
	view := h.view()
	assert.Contains(t, view, "Flash · Groups session")
	assert.Contains(t, view, "2 groups, 1 copied without an error")
	assert.Equal(t, 2, r.summary.Items)
	assert.Len(t, progress.Modes["flash:groups"].Course.Recent, 10)
}

func TestWordsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenWords())
	h.cfg.Settings.Session = 2
	d := h.start(listenWords)
	letters := len(d.prompt.Word)
	h.typeText(d.prompt.Word.Text())
	h.ended()
	h.press("enter")
	h.advance()
	letters += len(d.prompt.Word)
	h.ended()
	h.press("enter")

	h.advance()

	r := current[*results](h)
	view := h.view()
	assert.Contains(t, view, "Listen · Words session")
	assert.Contains(t, view, "2 words, 1 copied right (50%)")
	assert.NotContains(t, view, "answers")
	assert.NotContains(t, view, "mean response")
	answered := 0
	for _, c := range r.summary.Chars {
		answered += c.Answers
	}
	assert.Equal(t, letters, answered, "a row per sent letter")
}

func TestListenCallsignsRun(t *testing.T) {
	h := newHarness(t, seenCourses(24, listenCharacters, listenCallsigns))
	d := h.start(listenCallsigns)
	progress := h.cfg.Progress
	call := d.prompt.Word.Text()
	assert.Regexp(t, callsignAt24, call)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.prompt.Word}, d.durations), h.sound.plays[0].spans, "the callsign plays as one word")
	view := h.view()
	assert.Contains(t, view, "Listen · Callsigns")
	assert.Contains(t, view, "callsigns   0/50")
	assert.Contains(t, view, "type the callsign you hear")

	h.typeText(call)
	panel := ansi.Strip(d.typingPanel())
	assert.Contains(t, panel, call+"_")
	assert.NotContains(t, panel, gapMark)
	h.ended()
	h.press("enter")

	require.NotNil(t, d.item)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, progress.Modes["listen:callsigns"].Course.Recent)
	assert.Empty(t, progress.Modes["listen"].Course.Recent)
	assert.Contains(t, h.view(), "copied right")
}

func TestListenCallsignsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenCourses(24, listenCharacters, listenCallsigns))
	h.cfg.Settings.Session = 2
	d := h.start(listenCallsigns)
	h.typeText(d.prompt.Word.Text())
	h.ended()
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)

	h.press("esc")
	require.Equal(t, phasePaused, d.phase)
	h.press("enter")
	require.Equal(t, phaseReady, d.phase, "resuming from the feedback moves on")
	h.advance()
	require.Equal(t, phasePrompt, d.phase)
	h.typeText("EE")
	h.ended()
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	h.nextItem()

	current[*results](h)
	assert.Contains(t, h.view(), "2 callsigns, 1 copied right (50%)")
}

func TestSendCallsignsRun(t *testing.T) {
	h := newHarness(t, seenCourses(24, sendCharacters, sendCallsigns))
	d := h.start(sendCallsigns)
	call := d.prompt.Word.Text()
	assert.Regexp(t, callsignAt24, call)
	view := h.view()
	assert.Contains(t, view, "Send · Callsigns")
	assert.Contains(t, view, "key the callsign shown")

	h.keyItem(call, 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "a right callsign ends on its own")
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, []bool{true}, progress.Modes["send:callsigns"].Course.Recent)
	assert.Empty(t, progress.Modes["send"].Course.Recent)
	assert.Contains(t, progress.Profile().Rhythms, keyer.Straight, "a Send callsign teaches the learner's rhythm")
	assert.Contains(t, h.view(), "keyed right")
}

func TestListenMyCallsRun(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Callsign = "W1XYZ"
	d := h.start(listenMyCalls)
	var intros string
	for d.phase == phaseIntro {
		intros += d.prompt.Word[0].Text
		h.advance()
	}
	assert.Equal(t, "W1XYZ", intros, "each character comes in before the callsign")
	require.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, "W1XYZ", d.prompt.Word.Text())
	view := h.view()
	assert.Contains(t, view, "Listen · My calls   callsigns   0/50")
	assert.NotContains(t, view, "level")

	h.typeText("W1XYZ")
	h.ended()
	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Nil(t, cmd, "the feedback waits for Enter")
	assert.Contains(t, h.view(), "Enter next   Esc pause")
	progress := h.cfg.Progress
	assert.Equal(t, []bool{true}, progress.Modes["listen:mycalls"].Course.Recent)
	assert.NotContains(t, progress.Modes, "listen")
}

func TestListenMyCallsIntroducesMidSession(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Callsign, h.cfg.Settings.Contacts = "W1XYZ", []string{"K2ABC"}
	h.cfg.Settings.Session = 12
	d := h.start(listenMyCalls)

	var intros string
	calls := map[string]bool{}
	for range 12 {
		for d.phase == phaseIntro {
			intros += d.prompt.Word[0].Text
			h.advance()
		}
		require.Equal(t, phasePrompt, d.phase)
		call := d.prompt.Word.Text()
		for _, r := range call {
			assert.Contains(t, intros, string(r), "%c comes in before %s", r, call)
		}
		calls[call] = true
		h.typeText(call)
		h.ended()
		h.press("enter")
		require.Equal(t, phaseFeedback, d.phase)
		h.nextItem()
	}

	assert.Len(t, calls, 2, "both callsigns came up")
	assert.ElementsMatch(t, []rune("W1XYZK2ABC"), []rune(intros), "each character came in once")
	current[*results](h)
}

func TestSendMyCallsRun(t *testing.T) {
	h := newHarness(t, seenCourses(41, sendCharacters))
	h.cfg.Settings.Callsign = "W1XYZ"
	d := h.start(sendMyCalls)
	require.Equal(t, phasePrompt, d.phase, "the send characters course met every character")
	require.Equal(t, "W1XYZ", d.prompt.Word.Text())
	assert.Contains(t, h.view(), "key the callsign shown")

	h.keyItem("W1XYZ", 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "a right callsign ends on its own")
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, []bool{true}, progress.Modes["send:mycalls"].Course.Recent)
	assert.Empty(t, progress.Modes["send"].Course.Recent)
	assert.Contains(t, progress.Profile().Rhythms, keyer.Straight, "a Send callsign teaches the learner's rhythm")
}

func TestListenVocabularyRun(t *testing.T) {
	for _, m := range []drill.Material{drill.QCodes, drill.Abbreviations} {
		c := drill.Course{Kind: drill.Listen, Material: m}
		h, d := startItem(t, func() *store.File { return vocabularyProgress(c) }, c, "")
		item := d.prompt.Word.Text()
		meaning := m.Meaning(item)
		require.NotEmpty(t, meaning, item)
		assert.NotContains(t, h.view(), meaning, "%s: the Listen prompt keeps the meaning back", item)

		h.typeText(item)
		h.ended()
		cmd := h.press("enter")

		require.Equal(t, phaseFeedback, d.phase, m)
		assert.True(t, d.item.Full(), m)
		assert.Equal(t, []bool{true}, h.cfg.Progress.Modes["listen:"+string(m)].Course.Recent, m)
		assert.Nil(t, cmd, "%s: the feedback waits for Enter", m)
		view := h.view()
		assert.Contains(t, view, "sent  "+strings.Join(strings.Split(item, ""), " ")+"   "+meaning, m)
		assert.Contains(t, view, "Enter next   Esc pause", m)
		box := panelBox(t, h.view())
		assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "typed "), "%s: the rows keep their columns", m)

		h.now = h.now.Add(enterGuard)
		h.press("enter")
		assert.Equal(t, phasePrompt, d.phase, m)
	}
}

func TestSendAbbreviationsRun(t *testing.T) {
	progress := func() *store.File { return vocabularyProgress(sendAbbreviations) }
	h, d := startItem(t, progress, sendAbbreviations, "")
	item := d.prompt.Word.Text()
	meaning := drill.Abbreviations.Meaning(item)
	require.NotEmpty(t, meaning, item)
	panel := strings.Split(ansi.Strip(d.keyingPanel()), "\n")
	require.GreaterOrEqual(t, len(panel), 2)
	assert.Equal(t, strings.Join(strings.Split(item, ""), " "), panel[0])
	assert.Equal(t, meaning, panel[1], "the meaning sits under the item")
	assert.Contains(t, panel, "key the abbreviation shown")

	h.keyItem(item, 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, h.cfg.Progress.Modes["send:abbreviations"].Course.Recent)
	box := panelBox(t, h.view())
	assert.Contains(t, strings.Join(box, "\n"), "sent  "+strings.Join(strings.Split(item, ""), " ")+"   "+meaning)
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "keyed "), "the rows keep their columns")
}

func TestSendWordsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.cfg.Settings.Session = 2
	d := h.start(sendWords)
	h.keyItem(d.prompt.Word.Text(), 60*ms, 3)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	h.nextItem()
	h.keyItem("EEEE", 60*ms, 3)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)

	h.nextItem()

	current[*results](h)
	view := h.view()
	assert.Contains(t, view, "Send · Words session")
	assert.Contains(t, view, "2 words, 1 keyed right (50%)")

	held := keyMsg("enter")
	held.IsRepeat = true
	h.send(held)
	current[*results](h, "the Enter that opened the results, held, leaves them up")
}
