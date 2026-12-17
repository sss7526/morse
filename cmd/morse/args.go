package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/sss7526/morse/internal/store"
)

// addProgressFlag registers -progress on fs and returns a function that
// gives the path it names, or the default progress file.
func addProgressFlag(fs *flag.FlagSet) func() (string, error) {
	path := fs.String("progress", "", "progress file (default: morse/progress.json in the user config directory)")
	return func() (string, error) {
		if *path != "" {
			return *path, nil
		}
		return store.DefaultPath()
	}
}

// parseFlags parses args into fs. The flag package prints a bad flag and
// the usage itself, so parseFlags marks that error as printed; -h comes
// back as flag.ErrHelp.
func parseFlags(fs *flag.FlagSet, args []string) error {
	err := fs.Parse(args)
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		return printed{err}
	}
	return err
}

// printed is an error the flag package has printed.
type printed struct{ error }

func (p printed) Unwrap() error { return p.error }

// usageError is a bad argument. argFailure prints it and then the usage,
// the order the flag package prints a bad flag in.
type usageError struct {
	error
	usage func()
}

func (u usageError) Unwrap() error { return u.error }

// argFailure reports err from reading a subcommand's arguments and returns
// the exit code: 0 for -h, which the flag package has answered, and 2
// otherwise. prefix names the subcommand, as in "morse play".
func argFailure(stderr io.Writer, prefix string, err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if _, ok := errors.AsType[printed](err); ok {
		return 2
	}
	_, _ = fmt.Fprintln(stderr, prefix+":", err)
	if u, ok := errors.AsType[usageError](err); ok {
		u.usage()
	}
	return 2
}
