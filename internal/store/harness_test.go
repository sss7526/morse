package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
)

var (
	listen         = drill.Course{Kind: drill.Listen, Material: drill.Characters}
	listenGroups   = drill.Course{Kind: drill.Listen, Material: drill.Groups}
	listenWords    = drill.Course{Kind: drill.Listen, Material: drill.Words}
	listenProsigns = drill.Course{Kind: drill.Listen, Material: drill.Prosigns}
	read           = drill.Course{Kind: drill.Read, Material: drill.Characters}
	send           = drill.Course{Kind: drill.Send, Material: drill.Characters}
)

// writeFile writes content to a file in a new temporary directory and
// returns its path.
func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

// recordOf returns c's record in f, adding a new one when f has none.
func recordOf(f *File, c drill.Course) *drill.Record {
	r := f.record(c)
	f.Courses[c.Key()] = r
	return r
}
