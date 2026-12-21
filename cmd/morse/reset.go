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

	"github.com/charmbracelet/x/ansi"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/enum"
	"github.com/sss7526/morse/internal/store"
)

// stdin answers reset's confirmation. Tests replace it.
var stdin io.Reader = os.Stdin

var resetUsage = "usage: morse reset [flags] [MODE...]\n\n" + ansi.Wordwrap(fmt.Sprintf(
	"Clears saved progress after asking for confirmation. MODE is %s. "+
		"A mode alone clears every material's course in it, and a mode and material "+
		"such as listen:groups or listen:characters clears one. "+
		"Read holds only %s, and flash only %s. "+
		"Send alone also forgets the speed and rhythm the Send drills learned from your keying. "+
		"With no MODE, or with all, reset starts over and keeps the old progress file "+
		"with .bak added to its name. Settings stay as they are.",
	enum.Series(append(enum.Strings(drill.Kinds), "all"), "or"),
	offerNames(drill.Read), offerNames(drill.Flash),
), 75, "") + "\n\nflags:\n"

// offerNames lists the materials mode k offers, as in "characters and
// groups".
func offerNames(k drill.Kind) string {
	var names []string
	for _, m := range drill.Offers(k) {
		names = append(names, m.Name())
	}
	return enum.Series(names, "and")
}

func reset(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("reset", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprint(stderr, resetUsage)
		flags.PrintDefaults()
	}
	yes := flags.Bool("y", false, "reset without asking")
	progressPath := addProgressFlag(flags)
	if err := parseFlags(flags, args); err != nil {
		return argFailure(stderr, "morse reset", err)
	}
	targets, what, err := resetTargets(flags.Args())
	if err != nil {
		return argFailure(stderr, "morse reset", usageError{err, flags.Usage})
	}
	path, err := progressPath()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse reset:", err)
		return 1
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		_, _ = fmt.Fprintf(stdout, "No progress saved at %s.\n", path)
		return 0
	}
	if err == nil && !info.Mode().IsRegular() {
		_, _ = fmt.Fprintf(stderr, "morse reset: %s is not a progress file\n", path)
		return 1
	}
	unlock, warning, err := lock(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "morse reset: %v; quit it first\n", err)
		return 1
	}
	if warning != "" {
		_, _ = fmt.Fprintln(stderr, "morse reset:", warning)
	}
	defer unlock()
	// A reset of all progress reads nothing, so it also starts over from a
	// file this build cannot load.
	question := fmt.Sprintf("Reset %s in %s?", what, path)
	backup := kept(path)
	var progress *store.File
	if targets == nil {
		question += backup
	} else if progress, err = store.Load(path); err != nil {
		loadFailure(stderr, "morse reset", path, err)
		return 1
	}
	if !*yes {
		_, _ = fmt.Fprintf(stdout, "%s [y/N] ", question)
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		if answer := strings.ToLower(strings.TrimSpace(line)); answer != "y" && answer != "yes" {
			_, _ = fmt.Fprintln(stdout, "Nothing reset.")
			return 1
		}
	}
	if targets == nil {
		if err := os.Rename(path, path+".bak"); err != nil {
			_, _ = fmt.Fprintln(stderr, "morse reset:", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Reset all progress.%s\n", backup)
		return 0
	}
	for _, t := range targets {
		progress.Clear(t)
	}
	if err := store.Save(path, progress); err != nil {
		_, _ = fmt.Fprintln(stderr, "morse reset:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Reset %s.\n", what)
	return 0
}

// kept tells where reset all keeps the file at path, and that it replaces
// the backup an earlier reset left there.
func kept(path string) string {
	if _, err := os.Lstat(path + ".bak"); err == nil {
		return fmt.Sprintf(" The file stays as %s.bak, in place of the backup there.", path)
	}
	return fmt.Sprintf(" The file stays as %s.bak.", path)
}

// resetTargets returns the courses named in args, or nil for all progress,
// and how to describe them. A target without a material stands for every
// course of its mode.
func resetTargets(args []string) ([]drill.Course, string, error) {
	var targets []drill.Course
	var names []string
	oneMaterial := false
	for _, a := range args {
		if a == "all" {
			return nil, "all progress", nil
		}
		mode, material, found := strings.Cut(a, ":")
		k, err := drill.ParseKind(mode)
		if err != nil {
			return nil, "", fmt.Errorf("unknown mode %q", mode)
		}
		t := drill.Course{Kind: k}
		if found {
			m, err := drill.ParseMaterial(material)
			if err != nil {
				return nil, "", err
			}
			if err := drill.CheckOffered(k, m, func(o drill.Material) string { return mode + ":" + string(o) }); err != nil {
				return nil, "", err
			}
			t.Material = m
			oneMaterial = true
		}
		if slices.Contains(targets, t) {
			continue
		}
		targets = append(targets, t)
		names = append(names, t.Name())
	}
	if len(targets) == 0 {
		return nil, "all progress", nil
	}
	if oneMaterial && len(names) > 1 {
		// "read and flash groups progress" would read as two groups courses.
		for i := range names {
			names[i] += " progress"
		}
		return targets, enum.Series(names, "and"), nil
	}
	return targets, enum.Series(names, "and") + " progress", nil
}
