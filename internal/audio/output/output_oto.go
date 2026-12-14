//go:build darwin || windows

package output

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"github.com/ebitengine/oto/v3"
)

const bytesPerSample = 4

type otoStream struct {
	player *oto.Player
	rate   int
	device time.Duration
}

// Open starts a mono float32 player on the system output. oto allows one
// context per process, so Open succeeds at most once.
func Open(render Render, opts Options) (Stream, error) {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:      opts.SampleRate,
		ChannelCount:    1,
		Format:          oto.FormatFloat32LE,
		BufferSize:      opts.Latency,
		ApplicationName: opts.AppName,
	})
	if err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	<-ready
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	player := ctx.NewPlayer(&renderReader{render: render})
	// oto's default player buffer holds half a second, which would delay
	// every sample by that much.
	player.SetBufferSize(int(opts.Latency.Seconds()*float64(opts.SampleRate)) * bytesPerSample)
	player.Play()
	return &otoStream{player: player, rate: opts.SampleRate, device: opts.Latency}, nil
}

func (o *otoStream) Latency() (time.Duration, error) {
	if err := o.player.Err(); err != nil {
		return 0, err
	}
	queued := time.Duration(o.player.BufferedSize()) * time.Second / time.Duration(bytesPerSample*o.rate)
	return queued + o.device, nil
}

// Close pauses the player, which stops render calls. oto keeps its context,
// and so the device, open until the process exits.
func (o *otoStream) Close() error {
	o.player.Pause()
	return nil
}

type renderReader struct {
	render Render
	buf    []float32
}

func (r *renderReader) Read(p []byte) (int, error) {
	n := len(p) / bytesPerSample
	if cap(r.buf) < n {
		r.buf = make([]float32, n)
	}
	buf := r.buf[:n]
	r.render(buf)
	for i, v := range buf {
		binary.LittleEndian.PutUint32(p[i*bytesPerSample:], math.Float32bits(v))
	}
	return n * bytesPerSample, nil
}
