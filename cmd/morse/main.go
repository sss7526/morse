// Morse is a Morse code trainer for the terminal. It teaches by the Koch
// method in four skills: copying by ear, reading dot-dash patterns,
// reading a flashing lamp and sending from the keyboard.
//
// With no command, morse runs the trainer. morse help lists the commands.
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
  reset [SKILL...]    clear saved progress; morse reset -h lists the skills
  keytest             print the key events the terminal sends
  version             print the version

morse -screen-reader runs the trainer in plain lines for a screen reader.
`

// plainUsage holds the usage of each command that takes no flags.
var plainUsage = map[string]string{
	"keytest": "usage: morse keytest\n\nPrints the key events the terminal sends, and whether it reports key releases.\nCtrl+C quits.\n",
	"version": "usage: morse version\n\nPrints the version.\n",
}

var helpFlags = map[string]bool{"-h": true, "-help": true, "--help": true}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") && !helpFlags[args[0]] {
		return train(args, stdout, stderr)
	}
	if args[0] == "help" || helpFlags[args[0]] {
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	}
	printUsage := func() { _, _ = fmt.Fprint(stderr, usage) }
	switch args[0] {
	case "train":
		return train(args[1:], stdout, stderr)
	case "play":
		return play(args[1:], stdout, stderr)
	case "reset":
		return reset(args[1:], stdout, stderr)
	case "keytest", "version":
		if len(args) == 2 && helpFlags[args[1]] {
			_, _ = fmt.Fprint(stdout, plainUsage[args[0]])
			return 0
		}
		if len(args) > 1 {
			return argFailure(stderr, "morse "+args[0], usageError{fmt.Errorf("unexpected argument %q", args[1]), printUsage})
		}
		if args[0] == "keytest" {
			return keytest(stderr)
		}
		_, _ = fmt.Fprintf(stdout, "morse %s\n", resolveVersion(version, debug.ReadBuildInfo))
		return 0
	}
	return argFailure(stderr, "morse", usageError{fmt.Errorf("unknown command %q", args[0]), printUsage})
}

// resolveVersion falls back to the module version that go install and go
// build record when the build linked none in.
func resolveVersion(linked string, readBuildInfo func() (*debug.BuildInfo, bool)) string {
	if linked != "" {
		return linked
	}
	if info, ok := readBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "devel"
}

// failure reports err from running a subcommand and returns code. prefix
// names the subcommand, as in argFailure.
func failure(stderr io.Writer, prefix string, err error, code int) int {
	_, _ = fmt.Fprintln(stderr, prefix+":", err)
	return code
}
