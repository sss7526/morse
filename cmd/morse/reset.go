package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

const resetUsage = `usage: morse reset [flags] [MODE...]

Clears saved progress after asking for confirmation. MODE is listen,
groups, read, flash, send, or all. Listen and groups name the one course the
Listen and Groups drills share, and read and flash the one the Read and
Flash drills share. With no MODE, reset clears all progress. Settings stay
as they are.

flags:
`

var resetModes = map[string]drill.Kind{
	"listen": drill.Listen, "groups": drill.Listen,
	"read": drill.Read, "flash": drill.Read,
	"send": drill.Send,
}

func reset(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("reset", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprint(stderr, resetUsage)
		flags.PrintDefaults()
	}
	yes := flags.Bool("y", false, "reset without asking")
	path := flags.String("progress", "", "progress file (default: morse/progress.json in the user config directory)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	kinds, what, err := resetTargets(flags.Args())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse reset:", err)
		flags.Usage()
		return 2
	}
	if *path == "" {
		if *path, err = store.DefaultPath(); err != nil {
			_, _ = fmt.Fprintln(stderr, "morse reset:", err)
			return 1
		}
	}
	if _, err := os.Stat(*path); errors.Is(err, fs.ErrNotExist) {
		_, _ = fmt.Fprintf(stdout, "No progress saved at %s.\n", *path)
		return 0
	}
	progress, err := store.Load(*path)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse reset:", err)
		return 1
	}
	if !*yes {
		_, _ = fmt.Fprintf(stdout, "Reset %s in %s? [y/N] ", what, *path)
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		if answer := strings.ToLower(strings.TrimSpace(line)); answer != "y" && answer != "yes" {
			_, _ = fmt.Fprintln(stdout, "Nothing reset.")
			return 1
		}
	}
	progress.Reset(kinds...)
	if err := store.Save(*path, progress); err != nil {
		_, _ = fmt.Fprintln(stderr, "morse reset:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Reset %s.\n", what)
	return 0
}

// resetTargets returns the modes named in args, or none for all modes, and
// how to describe them.
func resetTargets(args []string) ([]drill.Kind, string, error) {
	var kinds []drill.Kind
	var names []string
	for _, a := range args {
		if a == "all" {
			return nil, "all progress", nil
		}
		k, ok := resetModes[a]
		if !ok {
			return nil, "", fmt.Errorf("unknown mode %q", a)
		}
		if slices.Contains(kinds, k) {
			continue
		}
		switch k {
		case drill.Listen:
			a = "listen and groups"
		case drill.Read:
			a = "read and flash"
		}
		kinds = append(kinds, k)
		names = append(names, a)
	}
	if len(kinds) == 0 {
		return nil, "all progress", nil
	}
	return kinds, strings.Join(names, ", ") + " progress", nil
}
