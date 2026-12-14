// Command linkcheck exits nonzero unless every binary named on its command
// line records CGO_ENABLED=0 in its build info and, if it is an ELF file, names
// no dynamic loader and no shared library.
//
// Usage: linkcheck BINARY...
package main

import (
	"debug/buildinfo"
	"debug/elf"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: linkcheck BINARY...")
		os.Exit(2)
	}
	failed := false
	for _, path := range os.Args[1:] {
		problems, err := check(path)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "linkcheck: %s: %v\n", path, err)
			failed = true
			continue
		}
		for _, problem := range problems {
			_, _ = fmt.Fprintf(os.Stderr, "linkcheck: %s: %s\n", path, problem)
			failed = true
		}
		if len(problems) == 0 {
			_, _ = fmt.Printf("linkcheck: %s: ok\n", path)
		}
	}
	if failed {
		os.Exit(1)
	}
}

// check returns one entry per linkage problem in the binary at path. Mach-O
// and PE binaries get the build info check only: macOS binaries always link
// libSystem, and Windows binaries always load system DLLs.
func check(path string) ([]string, error) {
	info, err := buildinfo.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var problems []string
	if cgo := buildSetting(info, "CGO_ENABLED"); cgo != "0" {
		problems = append(problems, fmt.Sprintf("build info records CGO_ENABLED=%q, want \"0\"", cgo))
	}

	f, err := elf.Open(path)
	if err != nil {
		if _, ok := errors.AsType[*elf.FormatError](err); ok {
			return problems, nil
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()

	elfProblems, err := checkELF(f)
	if err != nil {
		return nil, err
	}
	return append(problems, elfProblems...), nil
}

func checkELF(f *elf.File) ([]string, error) {
	var problems []string
	for _, prog := range f.Progs {
		if prog.Type != elf.PT_INTERP {
			continue
		}
		interp, err := io.ReadAll(prog.Open())
		if err != nil {
			return nil, fmt.Errorf("read PT_INTERP: %w", err)
		}
		problems = append(problems, "needs the dynamic loader "+strings.TrimRight(string(interp), "\x00"))
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		return nil, fmt.Errorf("read DT_NEEDED: %w", err)
	}
	for _, lib := range libs {
		problems = append(problems, "needs the shared library "+lib)
	}
	return problems, nil
}

func buildSetting(info *buildinfo.BuildInfo, key string) string {
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}
