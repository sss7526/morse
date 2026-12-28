package tui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio"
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
