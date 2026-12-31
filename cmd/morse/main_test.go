package main

import (
	"bytes"
	"os"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/testutil"
)

func buildInfo(mainVersion string) func() (*debug.BuildInfo, bool) {
	return func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: mainVersion}}, true
	}
}

func noBuildInfo() (*debug.BuildInfo, bool) { return nil, false }

// TestMain points the user config directory at a temporary one, so no test
// reads or writes the real settings and progress.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "morse-test-")
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		if err := os.Setenv(k, dir); err != nil {
			panic(err)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "-help", "--help"} {
		var stdout, stderr bytes.Buffer

		code := run([]string{arg}, &stdout, &stderr)

		assert.Equal(t, 0, code, arg)
		assert.Equal(t, usage, stdout.String(), arg)
		assert.Empty(t, stderr.String(), arg)
	}
}

func TestTheCommandsLineUpInTheUsage(t *testing.T) {
	_, list, _ := strings.Cut(usage, "commands:\n")
	list, _, _ = strings.Cut(list, "\n\n")
	for line := range strings.Lines(list) {
		assert.Regexp(t, `^  \S.{17}  \S`, line)
	}
}

func TestHelpForTheCommandsWithoutFlags(t *testing.T) {
	testutil.Swap(t, &runKeytest, func() error {
		assert.Fail(t, "help starts the key viewer")
		return nil
	})
	for _, name := range []string{"keytest", "version"} {
		for _, arg := range []string{"-h", "-help", "--help"} {
			var stdout, stderr bytes.Buffer

			code := run([]string{name, arg}, &stdout, &stderr)

			assert.Equal(t, 0, code, "%s %s", name, arg)
			assert.True(t, strings.HasPrefix(stdout.String(), "usage: morse "+name+"\n"), stdout.String())
			assert.Empty(t, stderr.String(), "%s %s", name, arg)
		}
	}
}

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"version"}, &stdout, &stderr)

	assert.Equal(t, 0, code)
	assert.Regexp(t, `^morse \S+\n$`, stdout.String())
	assert.Empty(t, stderr.String())
}

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name      string
		linked    string
		buildInfo func() (*debug.BuildInfo, bool)
		want      string
	}{
		{"linked version wins", "v1.2.3", buildInfo("v0.9.0"), "v1.2.3"},
		{"module version", "", buildInfo("v0.9.0"), "v0.9.0"},
		{"devel module version", "", buildInfo("(devel)"), "devel"},
		{"empty module version", "", buildInfo(""), "devel"},
		{"no build info", "", noBuildInfo, "devel"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolveVersion(tt.linked, tt.buildInfo))
		})
	}
}

func TestSubcommandsReportArgumentErrorsOneWay(t *testing.T) {
	for _, tc := range []struct {
		args        []string
		first       string
		usage       string
		notRepeated string
	}{
		{[]string{"-nosuch"}, "flag provided but not defined: -nosuch\n", "usage: morse [train]", "-nosuch"},
		{[]string{"train", "extra"}, "morse: unexpected argument \"extra\"\n", "usage: morse [train]", "extra"},
		{[]string{"play", "-nosuch", "E"}, "flag provided but not defined: -nosuch\n", "usage: morse play", "-nosuch"},
		{[]string{"play"}, "morse play: no text to play\n", "usage: morse play", "no text"},
		{[]string{"reset", "-nosuch"}, "flag provided but not defined: -nosuch\n", "usage: morse reset", "-nosuch"},
		{[]string{"reset", "bogus"}, "morse reset: unknown skill \"bogus\"\n", "usage: morse reset", "bogus"},
		{[]string{"keytest", "extra"}, "morse keytest: unexpected argument \"extra\"\n", "usage: morse [command]", "extra"},
		{[]string{"version", "extra"}, "morse version: unexpected argument \"extra\"\n", "usage: morse [command]", "extra"},
		{[]string{"bogus"}, "morse: unknown command \"bogus\"\n", "usage: morse [command]", "bogus"},
	} {
		var stdout, stderr bytes.Buffer
		assert.Equal(t, 2, run(tc.args, &stdout, &stderr), tc.args)
		out := stderr.String()
		assert.True(t, strings.HasPrefix(out, tc.first+tc.usage), "%q prints the error and then the usage:\n%s", tc.args, out)
		assert.Equal(t, 1, strings.Count(out, tc.notRepeated), "%q prints the error once", tc.args)
		assert.Equal(t, 1, strings.Count(out, tc.usage), "%q prints the usage once", tc.args)
		assert.Empty(t, stdout.String(), tc.args)
	}
}
