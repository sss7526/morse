//go:build darwin || windows

package output

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

// shared is the process's oto context, which oto lets a program create once.
var shared struct {
	sync.Mutex
	ctx *oto.Context
	err error
}

type otoStream struct {
	guard  *guard
	ctx    *oto.Context
	player *oto.Player
	rate   int
	device time.Duration
}

// open starts a mono float32 player on the system output. A context that
// failed stays failed, and every later open returns its error.
func open(g *guard, opts Options) (Stream, error) {
	ctx, err := context(opts)
	if err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	player := ctx.NewPlayer(&renderReader{render: g.fill})
	// oto's default player buffer holds half a second, which would delay
	// every sample by that much.
	player.SetBufferSize(bytesFor(opts.Latency, opts.SampleRate))
	player.Play()
	return &otoStream{guard: g, ctx: ctx, player: player, rate: opts.SampleRate, device: opts.Latency}, nil
}

func (o *otoStream) Latency() (time.Duration, error) {
	if err := o.Err(); err != nil {
		return 0, err
	}
	return queued(int64(o.player.BufferedSize()), o.rate) + o.device, nil
}

// Err reports a panic in the render function, then a driver failure, which
// oto keeps on the context, then an error reading from the player.
func (o *otoStream) Err() error {
	if err := o.guard.failed(); err != nil {
		return err
	}
	if err := o.ctx.Err(); err != nil {
		return fmt.Errorf("output: %w", err)
	}
	if err := o.player.Err(); err != nil {
		return fmt.Errorf("output: %w", err)
	}
	return nil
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

// context returns the shared context, which the first call creates with opts.
func context(opts Options) (*oto.Context, error) {
	shared.Lock()
	defer shared.Unlock()
	if shared.ctx == nil && shared.err == nil {
		var ready chan struct{}
		shared.ctx, ready, shared.err = oto.NewContext(&oto.NewContextOptions{
			SampleRate:      opts.SampleRate,
			ChannelCount:    1,
			Format:          oto.FormatFloat32LE,
			BufferSize:      opts.Latency,
			ApplicationName: opts.AppName,
		})
		if shared.err == nil {
			<-ready
		}
	}
	if shared.err != nil {
		return nil, shared.err
	}
	return shared.ctx, shared.ctx.Err()
}
