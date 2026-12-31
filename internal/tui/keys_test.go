package tui

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

// ownBindings returns every binding of k but the learner's keyer keys.
func ownBindings(k drillKeyMap) []key.Binding {
	return []key.Binding{k.start, k.resume, k.next, k.done, k.submit, k.erase, k.replay, k.giveUp, k.end, k.pause}
}

func TestEveryKeyOfABindingActs(t *testing.T) {
	t.Run("k and j move through the menu", func(t *testing.T) {
		h := newHarness(t, nil)
		h.press("k")
		assert.Equal(t, len(menuItems)-1, current[*menu](h).selected)
		h.press("j")
		assert.Equal(t, 0, current[*menu](h).selected)
	})
	t.Run("k and j move through the settings", func(t *testing.T) {
		h, _ := openSettings(t, nil)
		h.press("k")
		assert.Equal(t, len(settingRows)-1, current[*settingsScreen](h).selected)
		h.press("j")
		assert.Equal(t, 0, current[*settingsScreen](h).selected)
	})
	t.Run("k and j move through the resets", func(t *testing.T) {
		h := openResets(t, nil)
		h.press("k")
		assert.Equal(t, len(resetRows)-1, current[*resetsScreen](h).selected)
		h.press("j")
		assert.Equal(t, 0, current[*resetsScreen](h).selected)
	})
	t.Run("h and l choose a reset's material", func(t *testing.T) {
		h := openResets(t, nil)
		h.press("l")
		assert.Equal(t, 1, current[*resetsScreen](h).scope)
		h.press("h")
		assert.Equal(t, 0, current[*resetsScreen](h).scope)
	})
	t.Run("Esc leaves a rebinding", func(t *testing.T) {
		h, saves := openSettings(t, nil)
		h.selectRow("Straight key")
		h.press("enter")
		h.press("esc")
		s := current[*settingsScreen](h)
		assert.False(t, s.binding)
		assert.Empty(t, s.notice)
		assert.Empty(t, *saves)
	})
	t.Run("Space resumes", func(t *testing.T) {
		h := newHarness(t, seen(2, drill.Listen))
		d := h.start(listenCharacters)
		h.press("esc")
		h.press("space")
		assert.Equal(t, phasePrompt, d.phase)
	})
	t.Run("Space leaves the results", func(t *testing.T) {
		h := newHarness(t, seen(2, drill.Listen))
		h.start(listenCharacters)
		h.press("esc")
		h.press("esc")
		current[*results](h)
		h.press("space")
		current[*menu](h)
	})
}

func TestCapitalLettersMatch(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.press("O")
	current[*settingsScreen](h)
	h.selectRow("Reset progress")
	h.press("enter")
	h.selectReset("Read")
	h.press("enter")
	h.press("Y")
	assert.Equal(t, []drill.Course{{Skill: drill.Read}}, h.store.cleared, "Y confirms the reset")
	h.press("Q")
	current[*settingsScreen](h)
	h.press("Q")
	current[*menu](h)

	h.cfg.Settings.StraightKey = "z"
	h.press("S")
	h.advance()
	h.press("Z")
	assert.Contains(t, h.sound.keys, true, "Caps Lock leaves the learner's key working")
}

// TestBindingsRefuseTheDrillsOwnKeys checks that a key the drill acts on
// while it reads the learner's key or paddle cannot become the key or a
// paddle: the drill would take the press for itself.
func TestBindingsRefuseTheDrillsOwnKeys(t *testing.T) {
	keys := map[string]bool{}
	for _, name := range interruptKey.Keys() {
		keys[name] = true
	}
	for _, c := range []drill.Course{sendCharacters, sendWords} {
		h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
		d := h.start(c)
		require.Equal(t, phasePrompt, d.phase, c.Material)
		for _, b := range ownBindings(d.bindings()) {
			if b.Enabled() {
				for _, name := range b.Keys() {
					keys[name] = true
				}
			}
		}
	}

	require.Contains(t, keys, "enter", "a Send item takes Enter as done")
	for _, name := range slices.Sorted(maps.Keys(keys)) {
		s := store.DefaultSettings()
		s.StraightKey = name
		var refused *store.BindingError
		require.ErrorAs(t, s.Validate(), &refused, name)
		assert.True(t, refused.Reserved, name)
	}
}

func TestOwnBindingsListsEveryBinding(t *testing.T) {
	n := 0
	for f := range reflect.TypeFor[drillKeyMap]().Fields() {
		if f.Type == reflect.TypeFor[key.Binding]() {
			n++
		}
	}
	assert.Len(t, ownBindings(drillKeys), n)
}

func TestHelpLines(t *testing.T) {
	listen := seen(2, drill.Listen)
	for name, tc := range map[string]struct {
		progress *store.Progress
		reach    func(h *harness)
		want     string
	}{
		"menu": {nil, func(*harness) {}, "L R F S start   arrows choose   P progress   O settings   Q quit"},
		"settings": {nil, func(h *harness) { h.press("o") },
			"up/down select   left/right change   Esc menu"},
		"activity": {nil, func(h *harness) { h.press("p") }, "left/right page   Esc menu"},
		"courses": {nil, func(h *harness) {
			h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}
			h.openOverview()
			h.press("right")
		}, "left/right page   up/down select   Enter open   Esc menu"},
		"trend": {nil, func(h *harness) {
			h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now)}
			h.openCourse(0)
		}, "left/right page   up/down days, weeks, months   Esc courses"},
		"callsigns": {nil, func(h *harness) {
			h.press("o")
			h.selectRow("Callsigns")
			h.press("enter")
		}, "Tab other field   Esc save and return"},
		"resets": {nil, func(h *harness) {
			h.press("o")
			h.selectRow("Reset progress")
			h.press("enter")
		}, "up/down select   left/right material   Enter reset   Esc settings"},
		"results": {listen, func(h *harness) {
			h.start(listenCharacters)
			h.press("esc")
			h.press("esc")
		}, "Enter menu   Q quit"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, tc.progress)
			tc.reach(h)
			assert.Equal(t, tc.want, h.lastLine())
		})
	}
}

func TestHelpWrapsWithoutLosingAnEntry(t *testing.T) {
	k := drillKeys
	all := []key.Binding{k.submit, k.erase, k.replay, k.pause}
	one := ansi.Strip(helpLine(fullWidth, all...))
	assert.Equal(t, "Enter submit   Backspace delete   Tab replay   Esc pause", one)
	assert.Equal(t, "Enter submit   Backspace delete\nTab replay   Esc pause", trimRight(ansi.Strip(helpLine(minWidth, all...))))
}
