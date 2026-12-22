package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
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
		"With no MODE, or with all, reset starts over and keeps a copy of the old "+
		"database with .bak added to its name. Settings stay as they are.",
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
	fs := flag.NewFlagSet("reset", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, resetUsage)
		fs.PrintDefaults()
	}
	yes := fs.Bool("y", false, "reset without asking")
	dataPath := addDataFlag(fs)
	if err := parseFlags(fs, args); err != nil {
		return argFailure(stderr, "morse reset", err)
	}
	targets, what, err := resetTargets(fs.Args())
	if err != nil {
		return argFailure(stderr, "morse reset", usageError{err, fs.Usage})
	}
	path, err := dataPath()
	if err != nil {
		return failure(stderr, "morse reset", err, 1)
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		_, _ = fmt.Fprintf(stdout, "No progress saved at %s.\n", path)
		return 0
	}
	if err == nil && !info.Mode().IsRegular() {
		_, _ = fmt.Fprintf(stderr, "morse reset: %s is not a database\n", path)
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
	db, err := store.Open(path)
	if err == nil {
		defer func() { _ = db.Close() }()
		if targets == nil {
			err = db.Check()
		}
	}
	readable := err == nil
	switch {
	case readable:
	case targets == nil && errors.Is(err, store.ErrFormat):
		// A reset of all progress starts over from a file this build cannot
		// read.
	default:
		openFailure(stderr, "morse reset", path, err)
		return 1
	}
	question, backup := fmt.Sprintf("Reset %s in %s?", what, path), ""
	if targets == nil {
		backup = kept(path, readable)
	}
	if !*yes {
		_, _ = fmt.Fprintf(stdout, "%s%s [y/N] ", question, backup)
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		if answer := strings.ToLower(strings.TrimSpace(line)); answer != "y" && answer != "yes" {
			_, _ = fmt.Fprintln(stdout, "Nothing reset.")
			return 1
		}
	}
	switch {
	case targets != nil:
		err = db.Clear(targets...)
	case readable:
		if err = db.Backup(path + ".bak"); err == nil {
			err = db.ClearAll()
		}
	default:
		if db != nil {
			_ = db.Close()
		}
		err = store.SetAside(path, path+".bak")
	}
	if err != nil {
		openFailure(stderr, "morse reset", path, err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Reset %s.%s\n", what, backup)
	return 0
}

// kept tells where reset all keeps the database at path, and that it replaces
// the backup an earlier reset left there. A readable database is copied.
// Any other is renamed, and the settings in it go too.
func kept(path string, readable bool) string {
	verb := "The settings start over too. The file stays as"
	if readable {
		verb = "A copy stays as"
	}
	if _, err := os.Lstat(path + ".bak"); err == nil {
		return fmt.Sprintf(" %s %s.bak, in place of the backup there.", verb, path)
	}
	return fmt.Sprintf(" %s %s.bak.", verb, path)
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
