package tui

import (
	"cmp"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/store"
)

// slowStep is how long an update or a view takes before the log records it.
const slowStep = 50 * time.Millisecond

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

// noteSound records the delay measureLatency found, how long the query took, and
// how the output has called for samples since the last record.
func (c *Config) noteSound(took time.Duration) {
	args := []any{"delay", c.delay, "query", took}
	if c.Meter != nil {
		calls, samples, wait := c.Meter.Take()
		args = append(args, "calls", calls, "max_samples", samples, "max_wait", wait)
	}
	c.Log.Record("sound", args...)
}

// noteChange records the settings that differ between before and after, by name
// alone for those settingValues leaves out.
func (c *Config) noteChange(before, after store.Settings) {
	var args []any
	was, is := settingValues(before), settingValues(after)
	for i := 0; i < len(is); i += 2 {
		if was[i+1] != is[i+1] {
			args = append(args, is[i], is[i+1])
		}
	}
	var unshown []string
	for name, changed := range map[string]bool{
		"callsign": before.Callsign != after.Callsign,
		"contacts": !slices.Equal(before.Contacts, after.Contacts),
		"keys":     before.StraightKey != after.StraightKey || before.DitKey != after.DitKey || before.DahKey != after.DahKey,
	} {
		if changed {
			unshown = append(unshown, name)
		}
	}
	if unshown != nil {
		slices.Sort(unshown)
		args = append(args, "unshown", strings.Join(unshown, " "))
	}
	if args != nil {
		c.Log.Record("change", args...)
	}
}

// noteSlow records step, an update for msg or a view, of s that began at start
// and has now run for slowStep or longer.
func (c *Config) noteSlow(step string, s screen, msg tea.Msg, start time.Time) {
	if c.Log == nil {
		return
	}
	if took := c.Now().Sub(start); took >= slowStep {
		c.Log.Record("slow", "step", step, "screen", fmt.Sprintf("%T", s), "msg_type", fmt.Sprintf("%T", msg), "took", took)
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

// terminalValues returns what the environment says about the terminal.
func terminalValues(getenv func(string) string) []any {
	program := getenv("TERM_PROGRAM")
	if getenv("WT_SESSION") != "" {
		program = cmp.Or(program, "Windows Terminal")
	}
	return []any{
		"term", getenv("TERM"), "program", program,
		"tmux", getenv("TMUX") != "", "ssh", getenv("SSH_CONNECTION") != "",
	}
}
