package tui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheWindowPicksTheLayout(t *testing.T) {
	for _, tc := range []struct {
		width, height, columns int
		compact, tooSmall      bool
	}{
		{0, 0, 80, false, false},
		{80, 24, 80, false, false},
		{200, 60, 80, false, false},
		{79, 24, 79, true, false},
		{200, 23, 80, true, false},
		{40, 12, 40, true, false},
		{39, 12, 39, true, true},
		{40, 11, 40, true, true},
	} {
		c := &Config{width: tc.width, height: tc.height}
		assert.Equal(t, tc.compact, c.compact(), "%d by %d", tc.width, tc.height)
		assert.Equal(t, tc.tooSmall, c.tooSmall(), "%d by %d", tc.width, tc.height)
		assert.Equal(t, tc.columns, c.columns(), "%d by %d", tc.width, tc.height)
	}
}

func TestATooSmallWindowNamesBothSizes(t *testing.T) {
	h := newHarness(t, nil)
	h.resize(30, 10)
	assert.Equal(t, "morse needs a window of 40 by 12. This one is 30 by 10.", strings.Join(strings.Fields(h.view()), " "))

	h.press("o")
	h.resize(80, 24)
	assert.Contains(t, h.view(), "Character speed", "keys still work")
}

func TestFlowWrapsBetweenEntries(t *testing.T) {
	entries := []string{"dit 1", "dah 3", "gap 7"}
	assert.Equal(t, "dit 1  dah 3  gap 7", flow(entries, "  ", 19))
	assert.Equal(t, "dit 1  dah 3\ngap 7", flow(entries, "  ", 18))
	assert.Equal(t, "dit 1\ndah 3\ngap 7", flow(entries, "  ", 3))
	assert.Empty(t, flow(nil, "  ", 10))
}

func TestClipMarksWhatItLeavesOut(t *testing.T) {
	assert.Equal(t, "one two\nthree", clip("one two three", 8, 2))
	assert.Equal(t, "one two…", clip("one two three", 8, 1))
	assert.Equal(t, "one two\nthree…", clip("one two three four", 8, 2))
}

func TestWindowKeepsToItsRows(t *testing.T) {
	rows := []string{"one", "two", "three", "four"}
	assert.Equal(t, "one\ntwo", trimRight(window(rows, 5, 2, -1)))
	assert.Equal(t, "three\nfour", trimRight(window(rows, 5, 2, 3)), "the last rows fill it")
	assert.Equal(t, "two\nthr…", trimRight(window(rows, 4, 2, 1)))
}
