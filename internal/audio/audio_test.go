package audio

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

const rate = 48000

var testTone = Tone{Frequency: 600, Volume: 0.4, Ramp: DefaultRamp}

// scriptKeyer returns its elements in order, then false, and records the
// sample position of each call.
type scriptKeyer struct {
	s     *Synth
	marks []time.Duration
	space time.Duration
	calls []int64
}

func (k *scriptKeyer) Next() (time.Duration, time.Duration, bool) {
	k.calls = append(k.calls, k.s.pos)
	if len(k.marks) == 0 {
		return 0, 0, false
	}
	m := k.marks[0]
	k.marks = k.marks[1:]
	return m, k.space, true
}

func newSynth(t *testing.T, tone Tone) *Synth {
	t.Helper()
	s, err := NewSynth(rate, tone)
	require.NoError(t, err)
	return s
}

// gains renders n samples one at a time and returns the envelope gain applied
// to each.
func gains(s *Synth, n int) []float64 {
	out := make([]float64, n)
	buf := make([]float32, 1)
	for i := range out {
		s.Render(buf)
		out[i] = s.gain[s.level]
	}
	return out
}

func render(s *Synth, n int) []float32 {
	out := make([]float32, n)
	s.Render(out)
	return out
}

func closed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// downRuns renders n samples one at a time and returns the [start, end)
// sample ranges where the envelope rises or holds.
func downRuns(s *Synth, n int) []mark {
	var runs []mark
	buf := make([]float32, 1)
	prev := 0
	for i := range n {
		s.Render(buf)
		rising := s.level > prev || s.level == len(s.gain)-1
		prev = s.level
		switch {
		case rising && (len(runs) == 0 || runs[len(runs)-1].end != int64(i)):
			runs = append(runs, mark{int64(i), int64(i) + 1})
		case rising:
			runs[len(runs)-1].end++
		}
	}
	return runs
}

func TestNewSynthErrors(t *testing.T) {
	for _, tc := range []struct {
		rate int
		tone Tone
	}{
		{0, testTone},
		{rate, Tone{Frequency: 0, Volume: 0.5}},
		{rate, Tone{Frequency: rate / 2, Volume: 0.5}},
		{rate, Tone{Frequency: math.NaN(), Volume: 0.5}},
		{rate, Tone{Frequency: 600, Volume: 1.5}},
		{rate, Tone{Frequency: 600, Volume: -0.1}},
		{rate, Tone{Frequency: 600, Volume: math.NaN()}},
		{rate, Tone{Frequency: 600, Volume: 0.5, Ramp: -time.Millisecond}},
	} {
		_, err := NewSynth(tc.rate, tc.tone)
		assert.ErrorIs(t, err, errTone, "rate %d tone %+v", tc.rate, tc.tone)
	}
}

func TestSetTone(t *testing.T) {
	s := newSynth(t, testTone)
	require.NoError(t, s.SetTone(800, 0.2))
	s.SetKey(true)
	out := render(s, rate)
	var peak float32
	crossings := 0
	for i := 1; i < len(out); i++ {
		peak = max(peak, out[i])
		if out[i-1] < 0 && out[i] >= 0 {
			crossings++
		}
	}
	assert.InDelta(t, 0.2, peak, 1e-3)
	assert.InDelta(t, 800, crossings, 1)

	require.ErrorIs(t, s.SetTone(0, 0.2), errTone)
	require.ErrorIs(t, s.SetTone(800, 1.5), errTone)
	assert.InDelta(t, 0.2, s.volume, 0, "a rejected tone changes nothing")
}

func TestPlaySchedulesMarksOnSamples(t *testing.T) {
	s := newSynth(t, testTone)

	s.Play(testutil.Timeline(t, "K", timing.Speed{WPM: 20}), 0)

	// 20 WPM: dit 60 ms = 2880 samples, dah 8640.
	assert.Equal(t, []mark{{0, 8640}, {11520, 14400}, {17280, 25920}}, s.marks)
	assert.Equal(t, int64(25920), s.queued)
}

func TestPlayQueuesAfterScheduledTimeline(t *testing.T) {
	s := newSynth(t, testTone)
	render(s, 1000)

	s.Play(testutil.Timeline(t, "E", timing.Speed{WPM: 20}), 10*time.Millisecond)
	s.Play(testutil.Timeline(t, "E", timing.Speed{WPM: 20}), 100*time.Millisecond)

	assert.Equal(t, []mark{{1480, 4360}, {9160, 12040}}, s.marks)
}

func TestDoneClosesAfterFinalFall(t *testing.T) {
	s := newSynth(t, testTone)
	spans := testutil.Timeline(t, "PARIS", timing.Speed{WPM: 20})
	end := int(s.samples(timing.Total(spans)))
	ramp := len(s.gain) - 1

	done := s.Play(spans, 0)
	render(s, end+ramp-1)
	assert.False(t, closed(done))
	render(s, 1)
	assert.True(t, closed(done))
}

func TestStopFallsWithoutCutting(t *testing.T) {
	s := newSynth(t, testTone)
	done := s.Play(testutil.Timeline(t, "T", timing.Speed{WPM: 5}), 0)
	render(s, rate/10)

	s.Stop()

	assert.True(t, closed(done))
	assert.Empty(t, s.marks)
	g := gains(s, len(s.gain))
	assert.Greater(t, g[0], 0.9)
	assert.Zero(t, g[len(g)-1])
}

func TestPendingCountsDownToTheLastDone(t *testing.T) {
	s := newSynth(t, testTone)
	assert.Zero(t, s.Pending(), "nothing scheduled")

	spans := testutil.Timeline(t, "PARIS", timing.Speed{WPM: 20})
	samples := s.samples(timing.Total(spans)) + int64(len(s.gain)-1)
	s.Play(spans, 0)
	done := s.Play(spans, time.Second)
	samples += s.samples(time.Second) + s.samples(timing.Total(spans))
	duration := func(n int64) time.Duration { return time.Duration(float64(n) / rate * float64(time.Second)) }
	assert.Equal(t, duration(samples), s.Pending(), "Pending runs to the later timeline's done")

	render(s, rate/2)
	assert.Equal(t, duration(samples-rate/2), s.Pending())

	render(s, int(samples-rate/2))
	assert.True(t, closed(done))
	assert.Zero(t, s.Pending())

	s.Play(spans, 0)
	s.Stop()
	assert.Zero(t, s.Pending(), "Stop closes every channel")
}

func TestLiveKey(t *testing.T) {
	s := newSynth(t, testTone)
	ramp := len(s.gain) - 1

	s.SetKey(true)
	g := gains(s, ramp+10)
	assert.InDelta(t, 1.0, g[len(g)-1], 1e-12)

	s.SetKey(false)
	g = gains(s, ramp+10)
	assert.Zero(t, g[len(g)-1])
}

func TestKeyerElementsLandOnSamples(t *testing.T) {
	s := newSynth(t, testTone)
	k := &scriptKeyer{s: s, marks: []time.Duration{180 * time.Millisecond, 60 * time.Millisecond}, space: 60 * time.Millisecond}
	s.SetKeyer(k)

	// One sample per Render call, so every call may poll: elements still
	// start exactly where the previous space ends.
	runs := downRuns(s, 20000)

	assert.Equal(t, []mark{{0, 8640}, {11520, 14400}}, runs)
	assert.Equal(t, []int64{0, 11520, 17280}, k.calls[:3])
}

func TestKeyerPollsOncePerRenderWhileIdle(t *testing.T) {
	s := newSynth(t, testTone)
	k := &scriptKeyer{s: s}
	s.SetKeyer(k)
	for range 10 {
		render(s, 480)
	}
	assert.Len(t, k.calls, 10)
	assert.Equal(t, int64(480), k.calls[1])
}

func TestKeyerElementEndingMidBlockContinuesInBlock(t *testing.T) {
	s := newSynth(t, testTone)
	k := &scriptKeyer{s: s, marks: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond}, space: 5 * time.Millisecond}
	s.SetKeyer(k)
	render(s, 4800)
	assert.Equal(t, []int64{0, 720, 1440}, k.calls)
}

func TestSetKeyerNilEndsTheMark(t *testing.T) {
	s := newSynth(t, testTone)
	ramp := len(s.gain) - 1
	k := &scriptKeyer{s: s, marks: []time.Duration{time.Second}, space: 0}
	s.SetKeyer(k)
	g := gains(s, ramp+10)
	assert.InDelta(t, 1.0, g[len(g)-1], 1e-12)

	s.SetKeyer(nil)
	g = gains(s, ramp+10)
	assert.Zero(t, g[len(g)-1])
	assert.Len(t, k.calls, 1)
}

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

func TestSilentWithNothingScheduled(t *testing.T) {
	s := newSynth(t, testTone)

	for _, v := range render(s, rate/10) {
		require.Zero(t, v)
	}
}

func TestMarkEnvelope(t *testing.T) {
	s := newSynth(t, testTone)
	ramp := len(s.gain) - 1
	require.Equal(t, 240, ramp)

	s.Play([]timing.Span{{Duration: 10 * time.Millisecond}, {Down: true, Duration: 60 * time.Millisecond}}, 0)
	g := gains(s, 4000)

	start, end := 480, 480+2880
	for i := range start {
		require.Zero(t, g[i], "sample %d before the mark", i)
	}
	assert.Greater(t, g[start], 0.0)
	assert.Less(t, g[start+ramp-2], 1.0)
	for i := start + ramp - 1; i < end; i++ {
		require.InDelta(t, 1.0, g[i], 1e-12, "sample %d inside the mark", i)
	}
	assert.Less(t, g[end], 1.0)
	assert.Greater(t, g[end+ramp-2], 0.0)
	for i := end + ramp - 1; i < len(g); i++ {
		require.Zero(t, g[i], "sample %d after the fall", i)
	}

	// The two ramps are mirror images, so the envelope's area equals the
	// mark's length in samples.
	var area float64
	for _, v := range g {
		area += v
	}
	assert.InDelta(t, float64(end-start), area, 1e-9)
}

func TestFrequency(t *testing.T) {
	s := newSynth(t, Tone{Frequency: 700, Volume: 0.5, Ramp: DefaultRamp})
	s.SetKey(true)
	render(s, rate)

	out := render(s, rate)

	crossings := 0
	for i := 1; i < len(out); i++ {
		if (out[i-1] < 0) != (out[i] < 0) {
			crossings++
		}
	}
	assert.InDelta(t, 2*700, crossings, 2)
}

// A hard-keyed tone can jump by the full amplitude between two samples. With
// ramps, no step exceeds the sine's own slope plus the steepest ramp step.
func TestNoClicks(t *testing.T) {
	tone := Tone{Frequency: 600, Volume: 1, Ramp: DefaultRamp}
	s := newSynth(t, tone)
	ramp := float64(len(s.gain) - 1)
	limit := tone.Volume * (2*math.Pi*tone.Frequency/rate + math.Pi/(2*ramp))

	s.Play(testutil.Timeline(t, "CQ CQ DE <AR>", timing.Speed{WPM: 30}), 0)
	out := render(s, rate)
	s.Stop()
	out = append(out, render(s, rate/10)...)
	s.SetKey(true)
	out = append(out, render(s, 37)...)
	s.SetKey(false)
	out = append(out, render(s, rate/10)...)

	var peak float32
	for i := 1; i < len(out); i++ {
		peak = max(peak, float32(math.Abs(float64(out[i]-out[i-1]))))
	}
	assert.LessOrEqual(t, float64(peak), limit)
}
