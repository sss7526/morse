// Package running steps the summaries the trainer keeps of a stream of
// samples: an exponential moving average and a window of the newest values.
// Each caller stores its own summary between samples.
package running

// Toward moves current the weight's share of the way to sample. Called once
// per sample, it keeps an exponential moving average whose newest sample
// counts for weight.
//
// The conversion to T rounds the step before the add. That stops the
// compiler fusing the multiply and the add into one instruction, as it does
// on arm64 and not on amd64, so Toward returns the same value on every
// architecture.
func Toward[T ~int64 | ~float64](current, sample T, weight float64) T {
	return current + T(weight*float64(sample-current))
}

// Count returns how many answers in window are right.
func Count(window []bool) int {
	n := 0
	for _, ok := range window {
		if ok {
			n++
		}
	}
	return n
}

// Append adds v to window and drops the oldest values past n.
func Append[T any](window []T, v T, n int) []T {
	window = append(window, v)
	return window[max(len(window)-n, 0):]
}
