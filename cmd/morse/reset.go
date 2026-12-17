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
	"github.com/sss7526/morse/internal/tui"
)

var resetUsage = "usage: morse reset [flags] [MODE...]\n\n" + ansi.Wordwrap(fmt.Sprintf(
	"Clears saved progress after asking for confirmation. MODE is %s. "+
		"A mode alone clears every material's course in it, and a mode and material "+
		"such as listen:groups or listen:characters clears one. "+
		"Read holds only characters, and flash only characters and groups. "+
		"With no MODE, reset clears all progress. Settings stay as they are.",
	enum.Series(append(enum.Strings(drill.Kinds), "all"), "or"),
), 75, "") + "\n\nflags:\n"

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
	targets, what, err := resetTargets(flags.Args())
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
	if targets == nil {
		progress.Reset()
	}
	for _, t := range targets {
		if t.Material == "" {
			progress.Reset(t.Kind)
		} else {
			progress.ResetCourse(t)
		}
	}
	if err := store.Save(*path, progress); err != nil {
		_, _ = fmt.Fprintln(stderr, "morse reset:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Reset %s.\n", what)
	return 0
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
		name := mode
		if found {
			m, err := drill.ParseMaterial(material)
			if err != nil {
				return nil, "", err
			}
			if offered := tui.Materials(k); !slices.Contains(offered, m) {
				return nil, "", fmt.Errorf("%s has no %s course; want %s", mode, m, courseList(mode, offered))
			}
			t.Material = m
			name += " " + m.Name()
			oneMaterial = true
		}
		if slices.Contains(targets, t) {
			continue
		}
		targets = append(targets, t)
		names = append(names, name)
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

// courseList writes mode's courses of materials as reset takes them, such as
// "flash:characters or flash:groups".
func courseList(mode string, materials []drill.Material) string {
	keys := make([]string, len(materials))
	for i, m := range materials {
		keys[i] = mode + ":" + string(m)
	}
	return enum.Series(keys, "or")
}
