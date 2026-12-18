package configfile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	config, err := os.UserConfigDir()
	require.NoError(t, err)
	cache, err := os.UserCacheDir()
	require.NoError(t, err)

	got, err := Path("settings.json")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(config, "morse", "settings.json"), got)

	got, err = CachePath("update.json")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(cache, "morse", "update.json"), got)

	failed := errors.New("no home")
	_, err = under(func() (string, error) { return "", failed }, "settings.json")
	assert.ErrorIs(t, err, failed)
}

type sample struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func TestReadMissing(t *testing.T) {
	v := sample{Name: "kept"}
	found, err := Read(filepath.Join(t.TempDir(), "none.json"), &v)
	require.NoError(t, err)
	assert.False(t, found)
	assert.Equal(t, sample{Name: "kept"}, v, "a missing file leaves the value")
}

func TestReadBadJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))
	var v sample
	found, err := Read(path, &v)
	assert.True(t, found)
	require.ErrorContains(t, err, path)
}

func TestReadUnreadable(t *testing.T) {
	dir := t.TempDir()
	var v sample
	found, err := Read(dir, &v)
	require.Error(t, err, "a directory stands at path")
	assert.False(t, found)
}

func TestReadFillsOnlyTheFieldsTheFileHolds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "part.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"count": 3}`), 0o600))
	v := sample{Name: "kept"}
	found, err := Read(path, &v)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, sample{Name: "kept", Count: 3}, v)
}

func TestUnknownNamesWhatReadLeavesOut(t *testing.T) {
	type settings struct {
		Name      string `json:"name"`
		LeadIn    int    `json:"lead_in"`
		Materials struct {
			Listen string `json:"listen"`
		} `json:"materials"`
	}
	for content, want := range map[string]string{
		`{"name": "a", "volume": 2}`:         "volume",
		`{"leadin": 2}`:                      "leadin",
		`{"lead-in": 2}`:                     "lead-in",
		`{"materials": {"lisen": "groups"}}`: "materials.lisen",
		`{"a/b~c": 1}`:                       "a/b~c",
		`{"": 1, "volume": 2}`:               "",
		`{"volume": 2, "tone": 700}`:         "volume",
	} {
		path := filepath.Join(t.TempDir(), "s.json")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		got, found := Unknown[settings](path)

		assert.True(t, found, content)
		assert.Equal(t, want, got, content)
	}
	for _, content := range []string{
		`{"name": "a", "lead_in": 2, "materials": {"listen": "groups"}}`,
		`{}`,
		`{"NAME": "a", "Lead_In": 2}`,
		`{"materials": {"LISTEN": "groups"}}`,
	} {
		path := filepath.Join(t.TempDir(), "s.json")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		got, found := Unknown[settings](path)

		assert.False(t, found, content)
		assert.Empty(t, got, content)
	}
}

func TestUnknownFindsNoneInAFileItCannotDecode(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(bad, []byte(`{"name": `), 0o600))
	_, found := Unknown[sample](bad)
	assert.False(t, found, "Read reports the broken file")

	_, found = Unknown[sample](filepath.Join(dir, "none.json"))
	assert.False(t, found, "a missing file holds no member")

	type twoCases struct {
		Name  string `json:"name"`
		NAME  string `json:"NAME"`
		Count int    `json:"count"`
	}
	odd := filepath.Join(dir, "odd.json")
	require.NoError(t, os.WriteFile(odd, []byte(`{"Name": "a", "volume": 2}`), 0o600))
	var v twoCases
	_, err := Read(odd, &v)
	require.NoError(t, err)
	_, found = Unknown[twoCases](odd)
	assert.False(t, found, "a type the v1 options cannot match a name to without ambiguity")
}

func TestWriteRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "file.json")
	require.NoError(t, Write(path, sample{Name: "a", Count: 2}))

	data, err := os.ReadFile(path) // #nosec G304 -- the path is the test's own temporary file.
	require.NoError(t, err)
	indented, err := json.MarshalIndent(sample{Name: "a", Count: 2}, "", "  ")
	require.NoError(t, err)
	assert.Equal(t, string(indented)+"\n", string(data), "two-space indents and a closing newline")
	info, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm(), "Write makes the directory for the user alone")

	var v sample
	found, err := Read(path, &v)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, sample{Name: "a", Count: 2}, v)
}

func TestWriteLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.json")
	require.NoError(t, Write(path, sample{Name: "a"}))
	require.NoError(t, Write(path, sample{Name: "b"}))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "file.json", entries[0].Name())
}

func TestWriteRefusesAValueJSONCannotHold(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.json")
	require.NoError(t, Write(path, sample{Name: "a"}))

	require.Error(t, Write(path, map[string]any{"f": func() {}}))

	var v sample
	_, err := Read(path, &v)
	require.NoError(t, err)
	assert.Equal(t, sample{Name: "a"}, v, "a failed write leaves the previous file")
}

func TestWriteThatFailsToRenameLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.json")
	require.NoError(t, os.MkdirAll(filepath.Join(path, "inside"), 0o700))

	require.Error(t, Write(path, sample{Name: "a"}), "a directory stands at path")

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "file.json", entries[0].Name())
}
