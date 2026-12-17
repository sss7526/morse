package main

import (
	"bytes"
	"flag"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
