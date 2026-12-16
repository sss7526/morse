package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
)

// GoReleaser, and make for a clean tagged tree, set version through
// -ldflags "-X main.version=...".
var version string

const usage = `usage: morse [command] [arguments]

commands:
  train [flags]       run the trainer (the default); morse train -h lists the flags
  play [flags] TEXT   play TEXT in Morse; morse play -h lists the flags
  reset [MODE...]     clear saved progress; morse reset -h lists the modes
  keytest             print the key events the terminal sends
  version             print the version
`

var helpFlags = map[string]bool{"-h": true, "-help": true, "--help": true}

// stdin answers reset's confirmation. Tests replace it.
var stdin io.Reader = os.Stdin

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") && !helpFlags[args[0]] {
		return train(args, stderr)
	}
	switch args[0] {
	case "train":
		return train(args[1:], stderr)
	case "play":
		return play(args[1:], stdout, stderr)
	case "reset":
		return reset(args[1:], stdout, stderr)
	case "keytest":
		if len(args) != 1 {
			break
		}
		return keytest(stderr)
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
