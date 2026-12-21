//go:build linux || darwin || windows

package output

import "time"

// bytesPerSample is the size of one mono float32 sample, the format both
// outputs play.
const bytesPerSample = 4

// queued returns how long bytes of that audio play for at rate samples per
// second.
func queued(bytes int64, rate int) time.Duration {
	return time.Duration(bytes) * time.Second / time.Duration(bytesPerSample*rate)
}

// bytesFor returns how many bytes of audio play for d at rate samples per
// second, in whole samples: the reverse of queued.
func bytesFor(d time.Duration, rate int) int {
	return int(d.Seconds()*float64(rate)) * bytesPerSample
}
