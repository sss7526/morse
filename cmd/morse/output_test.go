package main

import (
	"bytes"
	"flag"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/testutil"
)

func TestLatencyFlag(t *testing.T) {
	parse := func(args ...string) (time.Duration, string, error) {
		var out bytes.Buffer
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.SetOutput(&out)
		latency := addLatencyFlag(fs)
		err := fs.Parse(args)
		return *latency, out.String(), err
	}

	got, _, err := parse()
	require.NoError(t, err)
	assert.Equal(t, defaultLatency, got)

	got, _, err = parse("-latency", "35ms")
	require.NoError(t, err)
	assert.Equal(t, 35*time.Millisecond, got)

	for _, bad := range []string{"0s", "-5ms"} {
		_, out, err := parse("-latency", bad)
		require.Error(t, err, bad)
		assert.Contains(t, err.Error(), bad+", want a positive duration")
		assert.Contains(t, out, "-latency duration", "the usage names the value a duration")
	}

	std := flag.NewFlagSet("test", flag.ContinueOnError)
	std.SetOutput(io.Discard)
	std.Duration("latency", 0, "")
	want := std.Parse([]string{"-latency", "soon"})
	require.Error(t, want)
	_, _, err = parse("-latency", "soon")
	assert.EqualError(t, err, want.Error(), "a value that is no duration fails as a duration flag does")
}

func TestReopenerClosesTheStreamBefore(t *testing.T) {
	var opened []*stoppable
	fail := false
	testutil.Swap(t, &openOutput, func(output.Render, output.Options) (output.Stream, error) {
		if fail {
			return nil, assert.AnError
		}
		for _, s := range opened {
			assert.Equal(t, 1, s.closes, "one stream at a time fills from render")
		}
		opened = append(opened, &stoppable{})
		return opened[len(opened)-1], nil
	})
	r := reopener{render: func([]float32) {}, latency: defaultLatency}

	for range 2 {
		_, err := r.open()
		require.NoError(t, err)
	}
	fail = true
	_, err := r.open()
	require.ErrorIs(t, err, assert.AnError)
	r.close()

	require.Len(t, opened, 2)
	assert.Equal(t, 1, opened[0].closes)
	assert.Equal(t, 1, opened[1].closes, "a stream closes once")
}

// stoppable is a stream that counts its closes.
type stoppable struct {
	stoppedStream
	closes int
}

func (s *stoppable) Close() error {
	s.closes++
	return nil
}
