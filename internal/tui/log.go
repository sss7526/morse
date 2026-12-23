package tui

import (
	"errors"
	"runtime/debug"

	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/store"
)

// stacked is an error that kept the stack of the panic behind it.
type stacked interface {
	error
	Stack() string
}

// noteError records err, met in the part of the program named in, and the stack
// of a panic behind it.
func (c *Config) noteError(in string, err error) {
	c.Log.Record("error", "in", in, "err", err)
	if s, ok := errors.AsType[stacked](err); ok {
		c.Log.Record("crash", "in", in, "err", err, "stack", s.Stack())
	}
}

// noteCrash records a panic of the function that defers it, and lets the panic
// go on to Bubble Tea, which restores the terminal.
func noteCrash(log *diag.Log) {
	if r := recover(); r != nil {
		log.Record("crash", "in", "screen", "err", r, "stack", string(debug.Stack()))
		panic(r)
	}
}

// settingValues returns the names and values of the settings a log may show,
// which leaves out the callsigns and the key bindings.
func settingValues(s store.Settings) []any {
	return []any{
		"wpm", s.WPM, "fwpm", s.FWPM, "keyer", s.Keyer, "tone", s.Tone, "volume", s.Volume, "noise", s.Noise,
		"session", s.Session, "pause", s.Pause(), "free_keying", s.FreeKeying, "update_check", s.UpdateCheck,
	}
}
