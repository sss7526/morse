package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/store"
)

// addDataFlag registers -data on fs and returns a function that gives the path
// of the database it names, or the default one, with links followed.
func addDataFlag(fs *flag.FlagSet) func() (string, error) {
	path := fs.String("data", "", "database of settings and progress (default: morse/morse.db in the user config directory)")
	return func() (string, error) {
		if *path != "" {
			return store.Target(*path), nil
		}
		return defaultPath()
	}
}

// defaultPath returns store.DefaultPath with links followed.
func defaultPath() (string, error) {
	path, err := store.DefaultPath()
	if err != nil {
		return "", err
	}
	return store.Target(path), nil
}

// lock locks path for this run of the command. It fails when another morse
// holds the file. When it cannot take the lock for another reason it
// returns a warning, and the command goes on without it.
func lock(path string) (unlock func(), warning string, err error) {
	unlock, err = store.Lock(path)
	if err != nil && !errors.Is(err, store.ErrLocked) {
		return unlock, fmt.Sprintf("%v; another morse could change the file too", err), nil
	}
	return unlock, "", err
}

// openFailure reports a database at path that failed and, for one this build
// cannot read or use, the command that starts over from it. A reset mends no
// other failure, such as a file another program has locked. It returns the
// exit code.
func openFailure(stderr io.Writer, prefix, path string, err error) int {
	failure(stderr, prefix, err, 1)
	switch {
	case errors.Is(err, store.ErrFormat):
		_, _ = fmt.Fprintf(stderr, "%s starts over, settings included, and keeps the file as %s.\n", resetAllCommand(path), asidePath(path))
	case errors.Is(err, store.ErrProgress):
		_, _ = fmt.Fprintf(stderr, "%s clears it and keeps the settings.\n", resetAllCommand(path))
	}
	return 1
}

// asidePath returns where a reset of all progress keeps the file at path when
// this build cannot read it.
func asidePath(path string) string { return path + ".bak" }

// resetAllCommand returns the command that resets all progress in path.
func resetAllCommand(path string) string {
	if def, err := defaultPath(); err == nil && def == path {
		return "morse reset all"
	}
	return "morse reset -data " + commandArg(runtime.GOOS, path) + " all"
}

// commandArg quotes s as an argument for a shell on goos when the shell
// would read a character of it. On Windows, where a path holds no quote
// mark, double quotes around a path with a space serve both cmd.exe and
// PowerShell; elsewhere single quotes serve a POSIX shell.
func commandArg(goos, s string) string {
	if goos == "windows" {
		if strings.Contains(s, " ") {
			return `"` + s + `"`
		}
		return s
	}
	plain := func(r rune) bool {
		return r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("/._-+:,@%=", r))
	}
	if s != "" && strings.IndexFunc(s, func(r rune) bool { return !plain(r) }) < 0 {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
