// Package running keeps a summary of a stream of samples: an exponential
// moving average, and a window of the newest values.
package running

// Toward moves current the weight's share of the way to sample. Called once
// per sample, it keeps an exponential moving average whose newest sample
// counts for weight.
func Toward[T ~int64 | ~float64](current, sample T, weight float64) T {
	return current + T(weight*float64(sample-current))
}

// Append adds v to window and drops the oldest values past n.
func Append[T any](window []T, v T, n int) []T {
	window = append(window, v)
	return window[max(len(window)-n, 0):]
}
