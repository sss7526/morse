package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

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

// reopens gives h an OpenSound that returns err, or its sound with a new output
// once *err is nil, and counts the calls.
func (h *harness) reopens(err *error) (calls *int) {
	h.t.Helper()
	calls = new(int)
	h.cfg.OpenSound = func() (Sounder, Output, error) {
		*calls++
		if *err != nil {
			return nil, nil, *err
		}
		h.output = &fakeOutput{latency: testLatency}
		return h.sound, h.output, nil
	}
	return calls
}

// checkSoundNow delivers a check of the output and the answer of the attempt to
// open one, if the app makes it.
func (h *harness) checkSoundNow() {
	h.t.Helper()
	before := len(h.ticks)
	cmd := h.send(soundCheckMsg{})
	if h.cfg.Sound == nil {
		require.NotNil(h.t, cmd)
		assert.Len(h.t, h.ticks, before, "the next check waits for the answer")
		h.send(cmd())
	}
	msg, due, ok := lastTick[soundCheckMsg](h)
	require.True(h.t, ok)
	assert.Equal(h.t, soundCheckMsg{}, msg)
	assert.Equal(h.t, h.now.Add(soundCheck), due)
}

func TestTheSoundReturnsOnTheMenu(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	down := errors.New("no server")
	calls := h.reopens(&down)
	h.checkSoundNow()
	assert.Zero(t, *calls, "an output that plays stays")

	h.output.err = errStreamClosed
	h.checkSoundNow()
	assert.Equal(t, 1, *calls)
	assert.Contains(t, h.view(), "No audio: output: stream closed", "the menu says why the sound went")
	h.checkSoundNow()
	assert.Equal(t, 2, *calls)

	down = nil
	h.checkSoundNow()
	assert.NotContains(t, h.view(), "No audio")
	require.NoError(t, h.cfg.SoundError)
	h.start(listenCharacters)
	assert.NotEmpty(t, h.sound.plays)
}

func TestTheSoundReturnsAfterAStartWithout(t *testing.T) {
	h := newHarness(t, nil)
	var up error
	h.reopens(&up)
	h.mute()

	_ = h.app.Init()
	_, _, watched := lastTick[soundCheckMsg](h)
	assert.True(t, watched)
	h.checkSoundNow()

	assert.Same(t, h.sound, h.cfg.Sound)
}

func TestADrillEndsBeforeItsSoundReturns(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	var up error
	h.reopens(&up)
	h.start(listenCharacters)
	h.output.err = errStreamClosed

	cmd := h.send(soundCheckMsg{})

	current[*results](h)
	assert.Contains(t, h.view(), "Audio stopped: output: stream closed")
	assert.Nil(t, h.cfg.Sound)
	var opened []tea.Msg
	for _, msg := range messagesOf(cmd) {
		if _, ok := msg.(soundOpenMsg); ok {
			opened = append(opened, msg)
		}
	}
	require.Len(t, opened, 1)
	h.send(opened[0])
	assert.NotNil(t, h.cfg.Sound)
}

func TestTheSoundReturnsDuringASilentDrill(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	var up error
	h.reopens(&up)
	d := h.start(sendCharacters)
	h.press("space")
	h.output.err = errStreamClosed
	h.checkSoundNow()
	h.release("space")
	h.sound.keys = nil

	h.press("space")

	assert.Same(t, d, current[*drillScreen](h))
	assert.Equal(t, []bool{true}, h.sound.keys, "the sidetone is back from the next press")
}

func TestTheSoundReturnsCleanAtTheSettingsOfNow(t *testing.T) {
	synth, err := audio.NewSynth(48000, audio.Tone{Frequency: 600, Volume: 0.5, Ramp: audio.DefaultRamp})
	require.NoError(t, err)
	peak := func() float64 {
		out := make([]float32, 48000)
		synth.Render(out) // which lets the ramp and the hiss settle
		synth.Render(out)
		return float64(slices.Max(out))
	}
	h := newHarness(t, nil)
	h.cfg.Sound = synth
	h.cfg.OpenSound = func() (Sounder, Output, error) { return synth, &fakeOutput{}, nil }
	synth.SetKey(true)
	require.NoError(t, synth.SetNoise(1))
	require.Positive(t, peak())

	h.output.err = errStreamClosed
	h.cfg.checkSound()
	_, applied := h.cfg.change(func(s *store.Settings) { s.Volume = 0.2 })
	require.True(t, applied)
	h.checkSoundNow()

	assert.Zero(t, peak(), "neither the key nor the hiss sounds on")
	h.cfg.Sound.SetKey(true)
	assert.InDelta(t, 0.2, peak(), 0.01, "the volume set while there was no sound")
}

func TestTheLogTakesEachOpenErrorOnce(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()
	err := errStreamClosed
	h.reopens(&err)
	h.output.err = errStreamClosed
	h.checkSoundNow()
	err = errors.New("no server")
	h.checkSoundNow()
	h.checkSoundNow()
	err = nil
	h.checkSoundNow()

	assert.Equal(t, 1, strings.Count(log(), `err="output: stream closed"`))
	assert.Equal(t, 1, strings.Count(log(), `msg=error in=sound err="no server"`))
	assert.Equal(t, 1, strings.Count(log(), "msg=sound opened=true"))
}

func TestARefusedToneLeavesTheSoundOff(t *testing.T) {
	h := newHarness(t, nil)
	var up error
	h.reopens(&up)
	h.mute()
	h.sound.toneErr = errors.New("device gone")

	h.checkSoundNow()

	assert.Nil(t, h.cfg.Sound)
}

func TestNothingWatchesAnOutputThatCannotReopen(t *testing.T) {
	h := newHarness(t, nil)
	assert.Nil(t, h.cfg.watchSound())
}
