package tui

import (
	"image/color"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

// assertPrints checks that cmd prints line above the view.
func assertPrints(t *testing.T, line string, cmd tea.Cmd, msgAndArgs ...any) {
	t.Helper()
	require.NotNil(t, cmd)
	assert.Equal(t, tea.Println(line)(), cmd(), msgAndArgs...)
}

func TestKeytestFollowsTheBackground(t *testing.T) {
	t.Cleanup(func() { usePalette(darkPalette) })
	k := NewKeytest(time.Now)
	dark := k.View().Content
	assert.Equal(t, tea.RequestBackgroundColor(), k.Init()())

	k.Update(tea.BackgroundColorMsg{Color: color.White})

	assert.NotEqual(t, dark, k.View().Content)
}

func TestKeytestPrintsEvents(t *testing.T) {
	now := testutil.T0
	k := NewKeytest(func() time.Time { return now })
	view := ansi.Strip(k.View().Content)
	assert.Contains(t, view, "kitty keyboard protocol: no reply")
	assert.Contains(t, view, "key releases: none yet")
	assert.True(t, k.View().KeyboardEnhancements.ReportEventTypes)

	_, cmd := k.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	assertPrints(t, "   0.000  press    space", cmd)

	now = now.Add(1500 * time.Millisecond)
	_, cmd = k.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " ", IsRepeat: true})
	assertPrints(t, "   1.500  repeat   space", cmd)

	now = now.Add(71 * time.Millisecond)
	_, cmd = k.Update(tea.KeyReleaseMsg{Code: tea.KeySpace, Text: " "})
	assertPrints(t, "   1.571  release  space  held 1571 ms", cmd)

	_, cmd = k.Update(tea.KeyReleaseMsg{Code: 'x', Text: "x"})
	assertPrints(t, "   1.571  release  x", cmd, "a release with no press seen has no hold time")

	view = ansi.Strip(k.View().Content)
	assert.Contains(t, view, "key releases: reported")
}

func TestKeytestReportsProtocol(t *testing.T) {
	k := NewKeytest(time.Now)
	k.Update(tea.KeyboardEnhancementsMsg{Flags: 3})
	view := ansi.Strip(k.View().Content)
	assert.Contains(t, view, "kitty keyboard protocol: on, flags 3")
	assert.Contains(t, view, "key releases: reported")
}

func TestKeytestQuitsOnCtrlC(t *testing.T) {
	k := NewKeytest(time.Now)
	_, cmd := k.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)
	assert.Equal(t, tea.Quit(), cmd())
}
