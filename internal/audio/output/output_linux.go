package output

import (
	"fmt"
	"math"
	"time"

	"github.com/jfreymuth/pulse"
	"github.com/jfreymuth/pulse/proto"
)

type pulseStream struct {
	guard  *guard
	client *pulse.Client
	stream *pulse.PlaybackStream
	rate   int
}

// Open connects to the PulseAudio server named by PULSE_SERVER, or to the
// socket under XDG_RUNTIME_DIR, and starts a mono float32 playback stream.
func Open(render Render, opts Options) (Stream, error) {
	client, err := pulse.NewClient(pulse.ClientApplicationName(opts.AppName))
	if err != nil {
		return nil, fmt.Errorf("output: connect to PulseAudio (a PulseAudio or PipeWire server must run for this user; sudo drops XDG_RUNTIME_DIR): %w", err)
	}
	g := newGuard(render)
	reader := pulse.Float32Reader(func(buf []float32) (int, error) {
		g.fill(buf)
		return len(buf), nil
	})
	stream, err := client.NewPlayback(reader,
		pulse.PlaybackMono,
		pulse.PlaybackSampleRate(opts.SampleRate),
		pulse.PlaybackLatency(opts.Latency.Seconds()),
		pulse.PlaybackMediaName(opts.AppName),
	)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("output: create playback stream: %w", err)
	}
	stream.Start()
	if err := stream.Error(); err != nil {
		stream.Close()
		client.Close()
		return nil, fmt.Errorf("output: start playback stream: %w", err)
	}
	return &pulseStream{guard: g, client: client, stream: stream, rate: stream.SampleRate()}, nil
}

// Latency adds the sink's device latency to the audio the stream has written
// to the server and the server has not yet played.
func (p *pulseStream) Latency() (time.Duration, error) {
	if err := p.Err(); err != nil {
		return 0, err
	}
	// The server echoes the request time back for clock comparison, which
	// Latency does not use, so the request leaves it zero.
	var reply proto.GetPlaybackLatencyReply
	err := p.client.RawRequest(&proto.GetPlaybackLatency{StreamIndex: p.stream.StreamIndex()}, &reply)
	if err != nil {
		return 0, fmt.Errorf("output: query latency: %w", err)
	}
	const maxMicros = math.MaxInt64 / int64(time.Microsecond)
	micros := uint64(reply.Latency)
	if micros > uint64(maxMicros) {
		return 0, fmt.Errorf("output: server reported a latency of %d µs", micros)
	}
	written := time.Duration(0)
	if ahead := reply.WriteIndex - reply.ReadIndex; ahead > 0 {
		written = queued(ahead, p.rate)
	}
	return time.Duration(micros)*time.Microsecond + written, nil
}

func (p *pulseStream) Err() error {
	if err := p.guard.failed(); err != nil {
		return err
	}
	if p.stream.Closed() {
		return ErrClosed
	}
	return nil
}

func (p *pulseStream) Close() error {
	p.stream.Close()
	p.client.Close()
	return nil
}
