package timing

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
)

const ms = time.Millisecond

func encode(t *testing.T, text string) []code.Word {
	t.Helper()
	words, err := code.Encode(text)
	require.NoError(t, err)
	return words
}

func durations(t *testing.T, s Speed) Durations {
	t.Helper()
	d, err := s.Durations()
	require.NoError(t, err)
	return d
}

func TestDurationsStandard(t *testing.T) {
	want := Durations{Dit: 60 * ms, Dah: 180 * ms, ElementGap: 60 * ms, CharGap: 180 * ms, WordGap: 420 * ms}

	assert.Equal(t, want, durations(t, Speed{WPM: 20}))
	assert.Equal(t, want, durations(t, Speed{WPM: 20, FWPM: 20}))
}

func TestDurationsFarnsworthKeepsCharacterSpeed(t *testing.T) {
	standard := durations(t, Speed{WPM: 20})
	farnsworth := durations(t, Speed{WPM: 20, FWPM: 10})

	assert.Equal(t, standard.Dit, farnsworth.Dit)
	assert.Equal(t, standard.Dah, farnsworth.Dah)
	assert.Equal(t, standard.ElementGap, farnsworth.ElementGap)
	assert.Greater(t, farnsworth.CharGap, standard.CharGap)
	assert.Greater(t, farnsworth.WordGap, standard.WordGap)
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
		got := Total(Timeline(paris, d)) + d.WordGap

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

	assert.Equal(t, 3*time.Second, Total(Timeline(encode(t, "PARIS"), d))+d.WordGap)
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

func down(d time.Duration) Span { return Span{Down: true, Duration: d} }
func up(d time.Duration) Span   { return Span{Duration: d} }

func TestTimeline(t *testing.T) {
	d := durations(t, Speed{WPM: 20})
	tests := []struct {
		text string
		want []Span
	}{
		{"K", []Span{down(180 * ms), up(60 * ms), down(60 * ms), up(60 * ms), down(180 * ms)}},
		{"EE", []Span{down(60 * ms), up(180 * ms), down(60 * ms)}},
		{"E E", []Span{down(60 * ms), up(420 * ms), down(60 * ms)}},
		{"<AR>", []Span{
			down(60 * ms), up(60 * ms), down(180 * ms), up(60 * ms), down(60 * ms),
			up(60 * ms), down(180 * ms), up(60 * ms), down(60 * ms),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			assert.Equal(t, tt.want, Timeline(encode(t, tt.text), d))
		})
	}
}

func TestTimelineEmpty(t *testing.T) {
	d := durations(t, Speed{WPM: 20})

	assert.Empty(t, Timeline(nil, d))
	assert.Empty(t, Timeline([]code.Word{{}}, d))
	assert.Equal(t, []Span{down(60 * ms)}, Timeline([]code.Word{{}, encode(t, "E")[0]}, d))
}

func TestWPMInvertsDurations(t *testing.T) {
	for _, wpm := range []float64{5, 12, 20, 35} {
		d, err := Speed{WPM: wpm}.Durations()
		require.NoError(t, err)
		assert.InDelta(t, wpm, WPM(d.Dit), 1e-6)
	}
}

func TestMark(t *testing.T) {
	d := Durations{Dit: 60 * ms, Dah: 180 * ms}
	assert.Equal(t, 60*ms, d.Mark(false))
	assert.Equal(t, 180*ms, d.Mark(true))
}

func TestFarnsworth(t *testing.T) {
	for fwpm, want := range map[float64]bool{0: false, -5: false, 10: true, 19.9: true, 20: false, 25: false} {
		assert.Equal(t, want, Speed{WPM: 20, FWPM: fwpm}.Farnsworth(), "FWPM %v at 20 WPM", fwpm)
	}
}

func TestTextTimeline(t *testing.T) {
	s := Speed{WPM: 20, FWPM: 10}
	got, err := TextTimeline("cq de", s)
	require.NoError(t, err)
	d, err := s.Durations()
	require.NoError(t, err)
	assert.Equal(t, Timeline(encode(t, "cq de"), d), got)

	_, err = TextTimeline("CQ#", s)
	require.ErrorContains(t, err, "code:", "text with no Morse fails as code.Encode does")

	_, err = TextTimeline("CQ", Speed{WPM: 0})
	require.ErrorIs(t, err, ErrSpeed)
}
