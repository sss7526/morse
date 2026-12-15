package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

func TestLoadMissingFile(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "none.json"))

	require.NoError(t, err)
	assert.Equal(t, Version, f.Version)
	assert.Empty(t, f.Modes)
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	f, err := Load(path)
	require.NoError(t, err)
	r := f.Record(drill.Listen, koch.LCWO)
	r.Course.Level = 5
	r.Course.Recent = []bool{true, false, true}
	r.Stats["K"] = &drill.CharStats{Results: []bool{true, true}, Response: 420 * time.Millisecond}
	f.Record(drill.Send, koch.LCWO).StraightDit = 98 * time.Millisecond

	require.NoError(t, Save(path, f))
	loaded, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, f, loaded)
	assert.Same(t, loaded.Modes[drill.Listen], loaded.Record(drill.Listen, koch.LCWO))
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary files left behind")
}

func TestRecordCreatesPerMode(t *testing.T) {
	f := &File{Version: Version, Modes: map[drill.Kind]*drill.Record{}}

	listen := f.Record(drill.Listen, koch.LCWO)
	read := f.Record(drill.Read, koch.LCWO)

	assert.NotSame(t, listen, read)
	assert.Equal(t, koch.StartLevel, read.Course.Level)
}

func TestLoadRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":      `{`,
		"wrong version": `{"version": 2, "modes": {}}`,
		"null record":   `{"version": 1, "modes": {"listen": null}}`,
		"bad level":     `{"version": 1, "modes": {"listen": {"course": {"order": "KMU", "level": 9}}}}`,
		"bad order":     `{"version": 1, "modes": {"listen": {"course": {"order": "K#", "level": 2}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

			_, err := Load(path)

			assert.Error(t, err)
		})
	}
}

func TestLoadFillsMissingMaps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version": 1, "modes": {"read": {"course": {"order": "KMU", "level": 2}}}}`), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	assert.NotNil(t, f.Modes[drill.Read].Stats)
}

func TestReset(t *testing.T) {
	f := &File{Version: Version, Modes: map[drill.Kind]*drill.Record{}}
	for _, k := range []drill.Kind{drill.Listen, drill.Read, drill.Send} {
		f.Record(k, koch.LCWO)
	}
	f.Reset(drill.Send, drill.Listen)
	assert.Equal(t, []drill.Kind{drill.Read}, kinds(f))

	f.Record(drill.Send, koch.LCWO)
	f.Reset()
	assert.Empty(t, f.Modes)
	assert.NotNil(t, f.Modes, "a reset file still takes new records")
}

func kinds(f *File) []drill.Kind {
	var out []drill.Kind
	for k := range f.Modes {
		out = append(out, k)
	}
	return out
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/config-home")
	t.Setenv("HOME", "/tmp/home")

	path, err := DefaultPath()

	require.NoError(t, err)
	assert.Equal(t, "progress.json", filepath.Base(path))
	assert.Equal(t, "morse", filepath.Base(filepath.Dir(path)))
}
