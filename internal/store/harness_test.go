package store

import (
	"context"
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

// recordOf returns c's record in f, adding a new one when f has none.
func recordOf(f *Progress, c drill.Course) *drill.Record {
	r := f.record(c)
	f.Courses[c] = r
	return r
}

// openDB opens a database at path until the test ends.
func openDB(t *testing.T, path string) *DB {
	t.Helper()
	db, err := Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// newDB opens a new database until the test ends.
func newDB(t *testing.T) *DB {
	t.Helper()
	return openDB(t, filepath.Join(t.TempDir(), "morse.db"))
}

// count returns how many rows table holds.
func count(t *testing.T, db *DB, table string) int {
	t.Helper()
	var n int
	require.NoError(t, db.db.QueryRowContext(context.Background(), "SELECT count(*) FROM "+table).Scan(&n))
	return n
}

// exec runs a statement on db.
func exec(t *testing.T, db *DB, statement string) {
	t.Helper()
	_, err := db.db.ExecContext(context.Background(), statement)
	require.NoError(t, err)
}
