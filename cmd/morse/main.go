package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

// make dist sets version through -ldflags "-X main.version=...".
var version string

const usage = `usage: morse <command> [arguments]

commands:
  play [flags] TEXT   play TEXT in Morse; morse play -h lists the flags
  version             print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "play":
		return play(args[1:], stdout, stderr)
	case "version":
		if len(args) != 1 {
			break
		}
		_, _ = fmt.Fprintf(stdout, "morse %s\n", resolveVersion(version, debug.ReadBuildInfo))
		return 0
	case "help", "-h", "-help", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	}
	_, _ = fmt.Fprint(stderr, usage)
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
