package audio

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

func TestTapPaddleSendsAtSetSpeed(t *testing.T) {
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	paddle, err := keyer.NewPaddle(keyer.Tap, d)
	require.NoError(t, err)
	s := newSynth(t, testTone)
	s.SetKeyer(paddle)

	render(s, 1000)
	paddle.Press(keyer.Dit)
	paddle.Press(keyer.Dah)

	// Elements start at the next Render call: dit 2880 samples, gap 2880,
	// dah 8640.
	runs := downRuns(s, 20000)
	assert.Equal(t, []mark{{0, 2880}, {5760, 14400}}, runs)
	assert.Equal(t, keyer.Dit, <-paddle.Sent())
	assert.Equal(t, keyer.Dah, <-paddle.Sent())
}

func TestPaddleWithConcurrentRender(t *testing.T) {
	d := testutil.Durations(t, timing.Speed{WPM: 40})
	paddle, err := keyer.NewPaddle(keyer.IambicB, d)
	require.NoError(t, err)
	s := newSynth(t, testTone)
	s.SetKeyer(paddle)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 200 {
			render(s, 480)
		}
	}()
	for range 200 {
		paddle.Press(keyer.Dit)
		paddle.Press(keyer.Dah)
		paddle.Release(keyer.Dit)
		paddle.Release(keyer.Dah)
	}
	<-done
	s.SetKeyer(nil)
	paddle.Close()
	n := 0
	for range paddle.Sent() {
		n++
	}
	assert.Positive(t, n)
}
