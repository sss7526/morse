// Package diag writes the diagnostic log: what morse received, what it did
// and what failed, with times.
package diag

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// firstKey starts every record, so Open can tell a log from another file.
const firstKey = "t"

// errOtherFile reports a file Open refuses to append to.
var errOtherFile = errors.New("the file holds something other than a morse log")

// Log writes diagnostic records, one a line. A nil Log writes nothing. Its
// methods may run on any goroutine but the audio one, which must not wait for a
// file.
type Log struct {
	handler slog.Handler
	now     func() time.Time
	start   time.Time
	// hide holds the paths that name the user, each before what replaces it.
	hide *strings.Replacer

	mu   sync.Mutex
	file io.WriteCloser
	err  error
}

// Open appends to the log at path, which it creates for the user alone. now
// gives the records' times, which count from this call. Open refuses a file
// that holds anything else.
func Open(path string, now func() time.Time) (*Log, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600) // #nosec G304 -- the user names the file.
	if err != nil {
		return nil, fmt.Errorf("diag: %w", err)
	}
	head := make([]byte, len(firstKey)+1)
	switch n, err := io.ReadFull(f, head); {
	case errors.Is(err, io.EOF):
	case err != nil && !errors.Is(err, io.ErrUnexpectedEOF):
		return nil, errors.Join(fmt.Errorf("diag: %w", err), f.Close())
	case string(head[:n]) != firstKey+"=":
		return nil, errors.Join(fmt.Errorf("diag: %s: %w", path, errOtherFile), f.Close())
	}
	return newLog(f, now), nil
}

func newLog(file io.WriteCloser, now func() time.Time) *Log {
	l := &Log{now: now, start: now(), hide: hideHome(), file: file}
	l.handler = slog.NewTextHandler(writer{l}, &slog.HandlerOptions{ReplaceAttr: l.attr})
	return l
}

// Record writes msg with args, which alternate names and values as in
// slog.Info. A duration reads in milliseconds.
func (l *Log) Record(msg string, args ...any) {
	if l == nil || l.Err() != nil {
		return
	}
	r := slog.NewRecord(l.now(), slog.LevelInfo, msg, 0)
	r.Add(args...)
	if err := l.handler.Handle(context.Background(), r); err != nil {
		l.fail(err)
	}
}

// Err returns the error that ended the log, or nil.
func (l *Log) Err() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Close closes the file.
func (l *Log) Close() error {
	if l == nil {
		return nil
	}
	return l.file.Close()
}

// attr writes the record's time as milliseconds since the start, leaves out
// the level, and hides the user's home folder.
func (l *Log) attr(_ []string, a slog.Attr) slog.Attr {
	switch v := a.Value.Resolve(); {
	case a.Key == slog.TimeKey && v.Kind() == slog.KindTime:
		return slog.Float64(firstKey, millis(v.Time().Sub(l.start)))
	case isLevel(v):
		return slog.Attr{}
	case v.Kind() == slog.KindDuration:
		return slog.Float64(a.Key, millis(v.Duration()))
	case v.Kind() == slog.KindString, v.Kind() == slog.KindAny:
		return slog.String(a.Key, l.hide.Replace(v.String()))
	}
	return a
}

func (l *Log) fail(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err == nil {
		l.err = err
	}
}

// writer passes the handler's lines to the log's file.
type writer struct{ log *Log }

func (w writer) Write(line []byte) (int, error) { return w.log.file.Write(line) }

// hideHome returns a replacer that writes the home folder as ~, in an error's
// quoted path too, where Windows separators are doubled, and in a crash stack,
// where they are slashes.
func hideHome() *strings.Replacer {
	home, err := os.UserHomeDir()
	if err != nil || len(home) < 2 {
		return strings.NewReplacer()
	}
	quoted := strconv.Quote(home)
	return strings.NewReplacer(home, "~", quoted[1:len(quoted)-1], "~", strings.ReplaceAll(home, `\`, "/"), "~")
}

// isLevel reports whether v is the level slog gives a record, which shares its
// key with a course's level.
func isLevel(v slog.Value) bool {
	_, ok := v.Any().(slog.Level)
	return ok
}

// millis returns d in milliseconds, to a tenth.
func millis(d time.Duration) float64 {
	return math.Round(d.Seconds()*1e4) / 10
}
