package jsonfile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sample struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// fixture writes content to a file in a new temporary directory and returns
// the file's path.
func fixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

// requireOnlyFile checks that dir holds the file name and nothing else.
func requireOnlyFile(t *testing.T, dir, name string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, name, entries[0].Name())
}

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
}

func TestReadMissing(t *testing.T) {
	v := sample{Name: "kept"}
	data, found, err := Read(filepath.Join(t.TempDir(), "none.json"), &v)
	require.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, data)
	assert.Equal(t, sample{Name: "kept"}, v, "a missing file leaves the value")
}

func TestReadBadJSON(t *testing.T) {
	path := fixture(t, "{")
	var v sample
	_, found, err := Read(path, &v)
	assert.True(t, found)
	require.ErrorContains(t, err, path)
}

func TestReadUnreadable(t *testing.T) {
	dir := t.TempDir()
	var v sample
	_, found, err := Read(dir, &v)
	require.Error(t, err, "a directory stands at path")
	assert.False(t, found)
}

func TestReadFillsOnlyTheFieldsTheFileHolds(t *testing.T) {
	path := fixture(t, `{"count": 3}`)
	v := sample{Name: "kept"}
	data, found, err := Read(path, &v)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, sample{Name: "kept", Count: 3}, v)
	assert.Equal(t, `{"count": 3}`, string(data), "Read returns the contents for Unknown")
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
		got, found := Unknown[settings]([]byte(content))

		assert.True(t, found, content)
		assert.Equal(t, want, got, content)
	}
	for _, content := range []string{
		`{"name": "a", "lead_in": 2, "materials": {"listen": "groups"}}`,
		`{}`,
		`{"NAME": "a", "Lead_In": 2}`,
		`{"materials": {"LISTEN": "groups"}}`,
	} {
		got, found := Unknown[settings]([]byte(content))

		assert.False(t, found, content)
		assert.Empty(t, got, content)
	}
}

func TestUnknownFindsNoneInDataItCannotDecode(t *testing.T) {
	_, found := Unknown[sample]([]byte(`{"name": `))
	assert.False(t, found, "Read reports the broken file")

	_, found = Unknown[sample](nil)
	assert.False(t, found, "Read gives a missing file no contents")

	type twoCases struct {
		Name  string `json:"name"`
		NAME  string `json:"NAME"`
		Count int    `json:"count"`
	}
	var v twoCases
	data, _, err := Read(fixture(t, `{"Name": "a", "volume": 2}`), &v)
	require.NoError(t, err)
	_, found = Unknown[twoCases](data)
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
	_, found, err := Read(path, &v)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, sample{Name: "a", Count: 2}, v)
}

func TestWriteLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.json")
	require.NoError(t, Write(path, sample{Name: "a"}))
	require.NoError(t, Write(path, sample{Name: "b"}))

	requireOnlyFile(t, dir, "file.json")
}

func TestWriteRefusesAValueJSONCannotHold(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.json")
	require.NoError(t, Write(path, sample{Name: "a"}))

	require.Error(t, Write(path, map[string]any{"f": func() {}}))

	var v sample
	_, _, err := Read(path, &v)
	require.NoError(t, err)
	assert.Equal(t, sample{Name: "a"}, v, "a failed write leaves the previous file")
}

func TestWriteThatFailsToRenameLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.json")
	require.NoError(t, os.MkdirAll(filepath.Join(path, "inside"), 0o700))

	require.Error(t, Write(path, sample{Name: "a"}), "a directory stands at path")

	requireOnlyFile(t, dir, "file.json")
}

func TestUnderReturnsTheDirectoryError(t *testing.T) {
	failed := errors.New("no home")
	_, err := under(func() (string, error) { return "", failed }, "settings.json")
	assert.ErrorIs(t, err, failed)
}
