package tui

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

func field(s *store.Settings, path []int) reflect.Value {
	return reflect.ValueOf(s).Elem().FieldByIndex(path)
}

// leafFields returns the index path of each field of typ that is not itself
// a struct, descending into those that are.
func leafFields(typ reflect.Type, prefix []int) [][]int {
	var out [][]int
	for i := range typ.NumField() {
		path := append(slices.Clone(prefix), i)
		if f := typ.Field(i); f.Type.Kind() == reflect.Struct {
			out = append(out, leafFields(f.Type, path)...)
		} else {
			out = append(out, path)
		}
	}
	return out
}

// changeField sets v to a value that differs from the one it holds.
func changeField(t *testing.T, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.Float64:
		v.SetFloat(v.Float() + 1)
	case reflect.Int:
		v.SetInt(v.Int() + 1)
	case reflect.String:
		v.SetString(v.String() + "x")
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Slice:
		v.Set(reflect.Append(v, reflect.Zero(v.Type().Elem())))
	default:
		require.FailNow(t, "changeField cannot change a "+v.Type().String())
	}
}

func TestSilentSoundPlaysNothing(t *testing.T) {
	cfg := &Config{}
	s := cfg.sound()
	assert.Equal(t, silent{}, s)
	assert.Nil(t, s.Play([]timing.Span{{Down: true, Duration: time.Second}}, 0), "after reads nil as a sound already over")
	require.NoError(t, s.SetTone(600, 0.5))
	require.NoError(t, s.SetNoise(1))
	s.Stop()
	s.SetKey(true)
	s.SetKeyer(nil)

	f := &fakeSound{}
	cfg.Sound = f
	assert.Same(t, f, cfg.sound())
}

func TestTheSynthesizerTakesTheHighestNoiseSetting(t *testing.T) {
	synth, err := audio.NewSynth(48000, audio.Tone{Frequency: 600})
	require.NoError(t, err)
	require.NoError(t, synth.SetNoise(store.MaxNoise))
}

func TestSoundWithNoOutputKeepsPlaying(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Output = nil
	h.cfg.checkSound()
	h.cfg.measureLatency()
	assert.Same(t, h.sound, h.cfg.Sound)
	assert.Zero(t, h.cfg.delay)
}

func TestCarryCopiesCallsigns(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run

	notice, applied := h.cfg.change(func(s *store.Settings) { s.Callsign, s.Contacts = "W1XYZ", []string{"K2ABC"} })

	assert.Empty(t, notice)
	assert.True(t, applied)
	require.Len(t, *saves, 1)
	assert.Equal(t, "W1XYZ", (*saves)[0].Callsign)
	assert.Equal(t, []string{"K2ABC"}, (*saves)[0].Contacts)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0, "the flag's speed goes unsaved")
	assert.Equal(t, "W1XYZ", h.cfg.Settings.Callsign)

	h.cfg.Settings.Contacts[0] = "N3DEF"
	assert.Equal(t, []string{"K2ABC"}, h.cfg.Saved.Contacts, "the saved contacts share no array with those in effect")
}

func TestChangeAppliesBeforeAToneError(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.sound.toneErr = errors.New("device gone")

	notice, applied := h.cfg.change(func(s *store.Settings) { s.Tone = 700 })

	assert.Equal(t, "device gone", notice)
	assert.True(t, applied)
	assert.InDelta(t, 700, h.cfg.Settings.Tone, 0)
	assert.Len(t, *saves, 1)
}

func TestCarryCoversEverySetting(t *testing.T) {
	before := store.DefaultSettings()
	typ := reflect.TypeFor[store.Settings]()
	var paths [][]int
	for _, path := range leafFields(typ, nil) {
		f := typ.FieldByIndex(path)
		require.True(t, f.IsExported(), "carry cannot reach the unexported %s", f.Name)
		paths = append(paths, path)
	}
	// flagged differs from before in every setting, as the saved settings
	// differ from those in effect when a flag overrides each of them.
	flagged := before
	for _, path := range paths {
		changeField(t, field(&flagged, path))
	}
	for _, path := range paths {
		name := typ.FieldByIndex(path).Name
		after := before
		changeField(t, field(&after, path))

		saved := before
		carry(&saved, before, after)
		assert.Equal(t, after, saved, "carry copies a change to %s", name)
		if v := field(&saved, path); v.Kind() == reflect.Slice {
			assert.NotEqual(t, field(&after, path).Pointer(), v.Pointer(), "carry clones %s", name)
		}

		saved = flagged
		want := flagged
		field(&want, path).Set(field(&after, path))
		carry(&saved, before, after)
		assert.Equal(t, want, saved, "carry copies nothing but %s", name)
	}
}
