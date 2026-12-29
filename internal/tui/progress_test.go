package tui

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/store/storetest"
)

func TestProgressLineListsTheNewestCharacters(t *testing.T) {
	for level, want := range map[int]string{
		2:  "level 2 of 41  K M",
		10: "level 10 of 41  K M U R E S N A P T",
		11: "level 11 of 41  … M U R E S N A P T L",
		41: "level 41 of 41  … B ? 4 7 C 1 D 6 0 X  (course complete)",
	} {
		assert.Equal(t, want, progressLine(koch.Standing{Order: koch.Order, Level: level}, true, ""), level)
	}
	full := koch.Standing{Order: koch.Order, Level: 41}
	kochtest.Fill(&full, koch.Window)
	assert.Equal(t, "level 41 of 41  … B ? 4 7 C 1 D 6 0 X  (last 50: 100%, course complete)", progressLine(full, true, ""))
	assert.Equal(t, "level 11 of 11  … AS SN CL HH CT SOS  (course complete)", progressLine(koch.Standing{Order: koch.Prosigns, Level: 11}, true, ""),
		"six prosigns fit the 19 columns")
}

func TestProgressLineShowsAccuracyOnceAnswered(t *testing.T) {
	assert.Equal(t, "level 2 of 11  AR SK  (not started)", progressLine(koch.Standing{Order: koch.Prosigns, Level: 2}, false, ""))
	assert.Equal(t, "level 5 of 41  K M U R E", progressLine(koch.Standing{Order: koch.Order, Level: 5}, true, ""),
		"a new level")
	s := koch.Standing{Order: koch.Order, Level: 5, Recent: []bool{true, true, false}}
	assert.Equal(t, "level 5 of 41  K M U R E  (last 3: 66%)", progressLine(s, true, ""))
}

func TestCourseLineNamesWhatHoldsTheNextCharacter(t *testing.T) {
	progress := seen(40, drill.Listen)
	r := progress.Courses[listenCharacters]
	storetest.Learn(r, koch.Window)
	cfg := &Config{Progress: progress}

	assert.Equal(t, "level 40 of 41  … 8 B ? 4 7 C 1 D 6 0  (last 50: 100%)", courseLine(cfg, listenCharacters, r.Standing))

	r.Stats['0'] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}, {}, {Correct: true}}}
	line := courseLine(cfg, listenCharacters, r.Standing)
	assert.Equal(t, "level 40 of 41  … 8 B ? 4 7 C 1 D 6 0  (last 50: 100%, 0: 2 of 8 needed)", line)
	assert.LessOrEqual(t, lipgloss.Width("      "+line), 80, "it fits under a menu row")

	storetest.Learn(r, koch.Window)
	r.Streaks['9'] = 1
	line = courseLine(cfg, listenCharacters, r.Standing)
	assert.Equal(t, "level 40 of 41  … 8 B ? 4 7 C 1 D 6 0  (last 50: 100%, 9: 1 of 2 needed)", line, "a lookalike of 0")
}

func TestCallsLineNeverReadsComplete(t *testing.T) {
	list := withCallsigns("W1XYZ", "K2ABC").Calls()
	calls := koch.Standing{Order: "W1XYZK2ABC", Level: 10}
	assert.True(t, calls.Complete(), "a My calls course starts with every character unlocked")
	assert.Equal(t, "W1XYZ and 1 contact  (not started)", callsLine(list, calls, false))
	calls.Recent = []bool{true, true, false}
	assert.Equal(t, "W1XYZ and 1 contact  (last 3: 66%)", callsLine(list, calls, true))
}
