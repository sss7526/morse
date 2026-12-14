package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

// make dist sets version through -ldflags "-X main.version=...".
var version string

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "version" {
		_, _ = fmt.Fprintf(stdout, "morse %s\n", resolveVersion(version, debug.ReadBuildInfo))
		return 0
	}
	_, _ = fmt.Fprintln(stderr, "usage: morse version")
	return 2
}

// resolveVersion falls back to the module version that go install and go
// build record when make dist did not link one in.
func resolveVersion(linked string, readBuildInfo func() (*debug.BuildInfo, bool)) string {
	if linked != "" {
		return linked
	}
	if info, ok := readBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "devel"
}
