// Package running keeps a window of the newest values of a stream, such as the
// answers of a course. Each caller stores its own window.
package running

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
