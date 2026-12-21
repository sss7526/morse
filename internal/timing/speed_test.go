package timing

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFarnsworth(t *testing.T) {
	for fwpm, want := range map[float64]bool{0: false, -5: false, 10: true, 19.9: true, 20: false, 25: false} {
		assert.Equal(t, want, Speed{WPM: 20, FWPM: fwpm}.Farnsworth(), "FWPM %v at 20 WPM", fwpm)
	}
}

func TestDurationsStandard(t *testing.T) {
	want := Durations{Dit: 60 * ms, Dah: 180 * ms, ElementGap: 60 * ms, charGap: 180 * ms, wordGap: 420 * ms}

	assert.Equal(t, want, durations(t, Speed{WPM: 20}))
	assert.Equal(t, want, durations(t, Speed{WPM: 20, FWPM: 20}))
}

func TestDurationsFarnsworthKeepsCharacterSpeed(t *testing.T) {
	standard := durations(t, Speed{WPM: 20})
	farnsworth := durations(t, Speed{WPM: 20, FWPM: 10})

	assert.Equal(t, standard.Dit, farnsworth.Dit)
	assert.Equal(t, standard.Dah, farnsworth.Dah)
	assert.Equal(t, standard.ElementGap, farnsworth.ElementGap)
	assert.Greater(t, farnsworth.charGap, standard.charGap)
	assert.Greater(t, farnsworth.wordGap, standard.wordGap)
}

// PARIS plus one word gap is the reference word: 50 dits at the character
// speed, and 60/FWPM seconds by the definition of the Farnsworth formula.
func TestParisWordLength(t *testing.T) {
	paris := encode(t, "PARIS")
	for _, s := range []Speed{
		{WPM: 5}, {WPM: 13}, {WPM: 20}, {WPM: 35},
		{WPM: 18, FWPM: 5}, {WPM: 20, FWPM: 10}, {WPM: 25, FWPM: 12.5}, {WPM: 30, FWPM: 29},
	} {
		d := durations(t, s)
		got := Total(Timeline(paris, d)) + d.wordGap

		fwpm := s.FWPM
		if fwpm == 0 {
			fwpm = s.WPM
			assert.InDelta(t, float64(50*d.Dit), float64(got), float64(time.Microsecond), "%+v", s)
		}
		want := time.Duration(math.Round(60 / fwpm * float64(time.Second)))
		assert.InDelta(t, float64(want), float64(got), float64(time.Microsecond), "%+v", s)
	}
}

func TestParisAt20WPMTakesThreeSeconds(t *testing.T) {
	d := durations(t, Speed{WPM: 20})

	assert.Equal(t, 3*time.Second, Total(Timeline(encode(t, "PARIS"), d))+d.wordGap)
}

func TestDurationsErrors(t *testing.T) {
	for _, s := range []Speed{
		{},
		{WPM: -5},
		{WPM: math.NaN()},
		{WPM: math.Inf(1)},
		{WPM: 20, FWPM: 25},
		{WPM: 20, FWPM: -1},
		{WPM: 20, FWPM: math.NaN()},
	} {
		_, err := s.Durations()
		assert.ErrorIs(t, err, ErrSpeed, "%+v", s)
	}
}

func TestMark(t *testing.T) {
	d := Durations{Dit: 60 * ms, Dah: 180 * ms}
	assert.Equal(t, 60*ms, d.Mark(false))
	assert.Equal(t, 180*ms, d.Mark(true))
}

func TestWPMInvertsDurations(t *testing.T) {
	for _, wpm := range []float64{5, 12, 20, 35} {
		d, err := Speed{WPM: wpm}.Durations()
		require.NoError(t, err)
		assert.InDelta(t, wpm, WPM(d.Dit), 1e-6)
	}
}
