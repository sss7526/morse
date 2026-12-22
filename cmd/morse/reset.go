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

// resetConfig is what a reset clears: the courses in targets, or all progress
// when it is nil, which what describes.
type resetConfig struct {
	yes      bool
	dataPath string
	targets  []drill.Course
	what     string
}

// offerNames lists the materials mode k offers, as in "characters and
// groups".
func offerNames(k drill.Kind) string {
	var names []string
	for _, m := range drill.Offers(k) {
		names = append(names, m.Name())
	}
	return enum.Series(names, "and")
}

func parseReset(args []string, stderr io.Writer) (resetConfig, error) {
	var cfg resetConfig
	fs := flag.NewFlagSet("reset", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, resetUsage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&cfg.yes, "y", false, "reset without asking")
	dataPath := addDataFlag(fs)
	if err := parseFlags(fs, args); err != nil {
		return cfg, err
	}
	var err error
	if cfg.targets, cfg.what, err = resetTargets(fs.Args()); err != nil {
		return cfg, usageError{err, fs.Usage}
	}
	cfg.dataPath, err = dataPath()
	return cfg, err
}

func reset(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseReset(args, stderr)
	if err != nil {
		return argFailure(stderr, "morse reset", err)
	}
	path := cfg.dataPath
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		_, _ = fmt.Fprintf(stdout, "No progress saved at %s.\n", path)
		return 0
	}
	if err == nil && !info.Mode().IsRegular() {
		return failure(stderr, "morse reset", fmt.Errorf("%s is not a database", path), 1)
	}
	unlock, warning, err := lock(path)
	if err != nil {
		return failure(stderr, "morse reset", fmt.Errorf("%w; quit it first", err), 1)
	}
	defer unlock()
	if warning != "" {
		_, _ = fmt.Fprintln(stderr, "morse reset:", warning)
	}
	db, err := openToReset(cfg)
	if err != nil {
		return openFailure(stderr, "morse reset", path, err)
	}
	if db != nil {
		defer func() { _ = db.Close() }()
	}
	backup := ""
	if cfg.targets == nil {
		backup = kept(path, db != nil)
	}
	if !cfg.yes && !confirmed(stdout, fmt.Sprintf("Reset %s in %s?%s", cfg.what, path, backup)) {
		_, _ = fmt.Fprintln(stdout, "Nothing reset.")
		return 1
	}
	if err := clearProgress(db, cfg); err != nil {
		return openFailure(stderr, "morse reset", path, err)
	}
	_, _ = fmt.Fprintf(stdout, "Reset %s.%s\n", cfg.what, backup)
	return 0
}

// openToReset opens the database cfg names. For a reset of all progress it
// returns nil for a file this build cannot read, which the reset sets aside.
func openToReset(cfg resetConfig) (*store.DB, error) {
	db, err := store.Open(cfg.dataPath)
	if err == nil && cfg.targets == nil {
		if err = db.Check(); err != nil {
			_ = db.Close()
		}
	}
	if err == nil {
		return db, nil
	}
	if cfg.targets == nil && errors.Is(err, store.ErrFormat) {
		return nil, nil
	}
	return nil, err
}

// confirmed asks question and reports whether stdin answers yes.
func confirmed(stdout io.Writer, question string) bool {
	_, _ = fmt.Fprintf(stdout, "%s [y/N] ", question)
	line, _ := bufio.NewReader(stdin).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}

// clearProgress clears what cfg names from db, after a backup when that is all
// progress. A nil db sets the file aside.
func clearProgress(db *store.DB, cfg resetConfig) error {
	switch {
	case db == nil:
		return store.SetAside(cfg.dataPath, backupPath(cfg.dataPath))
	case cfg.targets != nil:
		return db.Clear(cfg.targets...)
	}
	if err := db.Backup(backupPath(cfg.dataPath)); err != nil {
		return err
	}
	return db.ClearAll()
}

// kept tells where reset all keeps the database at path, and that it replaces
// the backup an earlier reset left there. A readable database is copied.
// Any other is renamed, and the settings in it go too.
func kept(path string, readable bool) string {
	verb := "The settings start over too. The file stays as"
	if readable {
		verb = "A copy stays as"
	}
	backup := backupPath(path)
	if _, err := os.Lstat(backup); err == nil {
		return fmt.Sprintf(" %s %s, in place of the backup there.", verb, backup)
	}
	return fmt.Sprintf(" %s %s.", verb, backup)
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
