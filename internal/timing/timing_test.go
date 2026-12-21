package timing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
)

func down(d time.Duration) Span { return Span{Down: true, Duration: d} }
func up(d time.Duration) Span   { return Span{Duration: d} }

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

func TestTotal(t *testing.T) {
	assert.Zero(t, Total(nil))
	assert.Equal(t, 300*ms, Total([]Span{down(60 * ms), up(180 * ms), down(60 * ms)}))
}
