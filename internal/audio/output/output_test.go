package output

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// brief is a limit that a stream which never answers runs into.
const brief = 20 * time.Millisecond

// testStream closes closed when Close runs.
type testStream struct{ closed chan struct{} }

func newTestStream() *testStream { return &testStream{closed: make(chan struct{})} }

func (*testStream) Latency() (time.Duration, error) { return 0, nil }
func (*testStream) Err() error                      { return nil }

func (s *testStream) Close() error {
	close(s.closed)
	return nil
}

func TestWithinReturnsAStreamThatTakesSamples(t *testing.T) {
	want := newTestStream()

	got, err := within(time.Minute, newGuard(func([]float32) {}), func(g *guard) (Stream, error) {
		go g.fill(make([]float32, 4))
		return want, nil
	})

	require.NoError(t, err)
	assert.Same(t, want, got)
}

func TestWithinReturnsTheErrorOfTheStart(t *testing.T) {
	got, err := within(time.Minute, newGuard(func([]float32) {}), func(*guard) (Stream, error) {
		return nil, assert.AnError
	})

	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, got)
}

func TestWithinClosesAStreamThatTakesNoSamples(t *testing.T) {
	s := newTestStream()

	got, err := within(brief, newGuard(func([]float32) {}), func(*guard) (Stream, error) { return s, nil })

	require.ErrorIs(t, err, errSlow)
	assert.Nil(t, got)
	<-s.closed
}

func TestWithinSilencesAndClosesAStreamThatComesLate(t *testing.T) {
	s := newTestStream()
	answer := make(chan struct{})
	rendered := false
	g := newGuard(func([]float32) { rendered = true })

	got, err := within(brief, g, func(g *guard) (Stream, error) {
		<-answer
		g.fill(make([]float32, 4))
		return s, nil
	})

	require.ErrorIs(t, err, errSlow)
	require.EqualError(t, err, "output: no answer in 3s")
	assert.Nil(t, got)
	close(answer)
	<-s.closed
	assert.False(t, rendered, "the late stream takes nothing from render")
}
