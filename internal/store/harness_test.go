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

func emptyFile() *File {
	return &File{Version: Version, Modes: map[string]*drill.Record{}}
}

// writeFile writes content to a file in a new temporary directory and
// returns its path.
func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}
