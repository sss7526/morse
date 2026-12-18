package tui

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// lastLine returns the bottom line of the screen on view, its help line.
func (h *harness) lastLine() string {
	lines := strings.Split(h.view(), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func TestHelpLines(t *testing.T) {
	listen := seen(2, drill.Listen)
	for name, tc := range map[string]struct {
		progress *store.File
		reach    func(h *harness)
		want     string
	}{
		"menu": {nil, func(*harness) {}, "L R F S start   up/down select   left/right material   O settings   Q quit"},
		"settings": {nil, func(h *harness) { h.press("o") },
			"up/down select   left/right change   Enter rebind, edit or reset   Esc menu"},
		"callsigns": {nil, func(h *harness) {
			h.press("o")
			h.selectRow("Callsigns")
			h.press("enter")
		}, "Tab other field   Esc save and return"},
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

func TestDrillHelpLines(t *testing.T) {
	listen := seen(2, drill.Listen)
	for name, tc := range map[string]struct {
		progress *store.File
		reach    func(h *harness)
		phase    phase
		want     string
	}{
		"ready":  {listen, func(h *harness) { h.press("l") }, phaseReady, "Esc pause"},
		"intro":  {nil, func(h *harness) { h.press("l"); h.advance() }, phaseIntro, "Esc pause"},
		"paused": {listen, func(h *harness) { h.start(listenCharacters); h.press("esc") }, phasePaused, "Enter resume   Esc end session"},
		"listen": {listen, func(h *harness) { h.start(listenCharacters) }, phasePrompt, "Tab replay   Esc pause"},
		"read":   {seen(2, drill.Read), func(h *harness) { h.start(readCharacters) }, phasePrompt, "Esc pause"},
		"flash":  {seen(2, drill.Flash), func(h *harness) { h.start(flashCharacters) }, phasePrompt, "Tab replay   Esc pause"},
		"prosign typed": {prosigns(drill.Listen, 2), func(h *harness) {
			h.start(listenProsigns)
			d := h.promptFor(ar)
			h.send(endedMsg{d.token})
			h.press("a")
		}, phasePrompt, "Backspace delete   Tab replay   Esc pause"},
		"listen groups": {seenCourses(2, listenCharacters, listenGroups), func(h *harness) { h.start(listenGroups) },
			phasePrompt, "Enter submit   Backspace delete   Tab replay   Esc pause"},
		"flash groups": {seenCourses(2, flashCharacters, flashGroups), func(h *harness) { h.start(flashGroups) },
			phasePrompt, "Enter submit   Backspace delete   Tab replay   Esc pause"},
		"send straight": {seen(2, drill.Send), func(h *harness) {
			h.useKeyer(keyer.Straight)
			h.start(sendCharacters)
		}, phasePrompt, "Space key   Esc pause"},
		"send iambic": {seen(2, drill.Send), func(h *harness) {
			h.useKeyer(keyer.IambicB)
			h.start(sendCharacters)
		}, phasePrompt, "[ dit   ] dah   Esc pause"},
		"send paused": {seen(2, drill.Send), func(h *harness) {
			h.useKeyer(keyer.Straight)
			h.start(sendCharacters)
			h.press("esc")
		}, phasePaused, "Enter resume   Esc end session"},
		"send words straight": {seenCourses(8, sendCharacters, sendWords), func(h *harness) { h.start(sendWords) },
			phasePrompt, "Space key   Enter done   Esc pause"},
		"send words iambic": {seenCourses(8, sendCharacters, sendWords), func(h *harness) {
			h.useKeyer(keyer.IambicA)
			h.start(sendWords)
		}, phasePrompt, "[ dit   ] dah   Enter done   Esc pause"},
		"feedback": {listen, func(h *harness) {
			d := h.start(listenCharacters)
			h.press(d.prompt.Word[0].Text)
		}, phaseFeedback, "Esc pause"},
		"feedback that waits": {seenCourses(24, listenCharacters, listenCallsigns), func(h *harness) {
			d := h.start(listenCallsigns)
			h.typeText(d.prompt.Word.Text())
			h.ended()
			h.press("enter")
		}, phaseFeedback, "Enter next   Esc pause"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, tc.progress)
			tc.reach(h)
			assert.Equal(t, tc.phase, current[*drillScreen](h).phase)
			assert.Equal(t, tc.want, h.lastLine())
		})
	}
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

// ownBindings returns every binding of k but the learner's keyer keys.
func ownBindings(k drillKeyMap) []key.Binding {
	return []key.Binding{k.resume, k.next, k.done, k.submit, k.erase, k.replay, k.end, k.pause}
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
