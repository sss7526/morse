package update

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

// release starts a server that answers every request with status and body,
// and returns it with its request count.
func release(t *testing.T, status int, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

func tagged(tag string) string { return `{"tag_name":"` + tag + `","draft":false}` }

func checker(t *testing.T, url, version string) Checker {
	t.Helper()
	return Checker{
		Version:   version,
		URL:       url,
		StatePath: filepath.Join(t.TempDir(), "morse", "update.json"),
		Now:       func() time.Time { return testutil.T0 },
	}
}

func writeState(t *testing.T, path string, st state) {
	t.Helper()
	data, err := json.Marshal(st)
	require.NoError(t, err)
	writeFile(t, path, string(data))
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func readState(t *testing.T, path string) state {
	t.Helper()
	data, err := os.ReadFile(path) // #nosec G304 -- the path is the test's own temporary file.
	require.NoError(t, err)
	var st state
	require.NoError(t, json.Unmarshal(data, &st))
	return st
}

func TestNewerFindsANewerRelease(t *testing.T) {
	var header http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		_, _ = w.Write([]byte(tagged("v0.3.0")))
	}))
	defer srv.Close()
	c := checker(t, srv.URL, "v0.2.0")

	assert.Equal(t, "v0.3.0", c.Newer())

	assert.Equal(t, "application/vnd.github+json", header.Get("Accept"))
	assert.Equal(t, "2022-11-28", header.Get("X-GitHub-Api-Version"))
	assert.Equal(t, "morse/v0.2.0", header.Get("User-Agent"))
	assert.Equal(t, state{Checked: testutil.T0, Latest: "v0.3.0"}, readState(t, c.StatePath))
}

func TestNewerIgnoresOlderAndEqual(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.1.0"} {
		srv, _ := release(t, http.StatusOK, tagged(tag))
		assert.Empty(t, checker(t, srv.URL, "v0.2.0").Newer(), tag)
	}
}

func TestNewerSkipsADevelBuild(t *testing.T) {
	srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))

	assert.Empty(t, checker(t, srv.URL, "devel").Newer())
	assert.Zero(t, requests.Load())
}

func TestNewerCountsAPseudoVersion(t *testing.T) {
	const pseudo = "v0.2.1-0.20261216183410-368dfe7ffc03"
	for tag, want := range map[string]string{"v0.2.0": "", "v0.2.1": "v0.2.1"} {
		srv, _ := release(t, http.StatusOK, tagged(tag))
		assert.Equal(t, want, checker(t, srv.URL, pseudo).Newer(), tag)
	}
}

func TestNewerUsesAFreshState(t *testing.T) {
	for checked, asks := range map[time.Time]bool{
		testutil.T0.Add(-time.Hour):              false,
		testutil.T0.Add(-interval + time.Second): false,
		testutil.T0.Add(-interval):               true,
		testutil.T0.Add(24 * time.Hour):          true,
		testutil.T0.Add(-30 * 24 * time.Hour):    true,
	} {
		srv, requests := release(t, http.StatusOK, tagged("v0.4.0"))
		c := checker(t, srv.URL, "v0.2.0")
		writeState(t, c.StatePath, state{Checked: checked, Latest: "v0.3.0"})

		got := c.Newer()

		if asks {
			assert.Equal(t, int32(1), requests.Load(), checked)
			assert.Equal(t, "v0.4.0", got, checked)
			assert.Equal(t, state{Checked: testutil.T0, Latest: "v0.4.0"}, readState(t, c.StatePath), checked)
		} else {
			assert.Zero(t, requests.Load(), checked)
			assert.Equal(t, "v0.3.0", got, checked)
		}
	}
}

func TestNewerFailuresGiveNoNotice(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
		_, _ = w.Write([]byte(tagged("v0.3.0")))
	}))
	defer slow.Close()
	big := `{"pad":"` + strings.Repeat("x", maxBody) + `","tag_name":"v0.3.0"}`
	urls := map[string]string{"closed server": closed.URL, "slow server": slow.URL}
	for name, answer := range map[string]struct {
		status int
		body   string
	}{
		"status 500":     {http.StatusInternalServerError, tagged("v0.3.0")},
		"status 403":     {http.StatusForbidden, tagged("v0.3.0")},
		"malformed JSON": {http.StatusOK, `{"tag_name":`},
		"not semver":     {http.StatusOK, tagged("release-3")},
		"no tag":         {http.StatusOK, `{}`},
		"too long":       {http.StatusOK, big},
	} {
		srv, _ := release(t, answer.status, answer.body)
		urls[name] = srv.URL
	}

	testutil.Swap(t, &timeout, 50*time.Millisecond)
	for name, url := range urls {
		c := checker(t, url, "v0.2.0")
		assert.Empty(t, c.Newer(), name)
		assert.NoFileExists(t, c.StatePath, name)

		stale := state{Checked: testutil.T0.Add(-2 * interval), Latest: "v0.2.5"}
		writeState(t, c.StatePath, stale)
		assert.Equal(t, "v0.2.5", c.Newer(), "%s: the version on file still shows", name)
		assert.Equal(t, stale, readState(t, c.StatePath), name)
	}
}

func TestNewerWithoutState(t *testing.T) {
	srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))
	c := checker(t, srv.URL, "v0.2.0")
	c.StatePath = ""
	t.Chdir(t.TempDir())

	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, int32(2), requests.Load())
	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	assert.Empty(t, entries, "no state file and no temporary file")
}

func TestNewerWritesTheStateIndented(t *testing.T) {
	srv, _ := release(t, http.StatusOK, tagged("v0.3.0"))
	c := checker(t, srv.URL, "v0.2.0")

	c.Newer()

	data, err := os.ReadFile(c.StatePath)
	require.NoError(t, err)
	assert.Equal(t, "{\n  \"checked\": \""+testutil.T0.Format(time.RFC3339)+"\",\n  \"latest\": \"v0.3.0\"\n}\n", string(data))
}

func TestNewerIgnoresACorruptState(t *testing.T) {
	fresh := testutil.T0.Add(-time.Hour).Format(time.RFC3339)
	for _, content := range []string{"{", `{"checked":"` + fresh + `","latest":5}`} {
		srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))
		c := checker(t, srv.URL, "v0.2.0")
		writeFile(t, c.StatePath, content)

		assert.Equal(t, "v0.3.0", c.Newer(), content)
		assert.Equal(t, int32(1), requests.Load(), content)
	}
}

func TestNewerSecondCallWithinADayAsksNothing(t *testing.T) {
	srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))
	c := checker(t, srv.URL, "v0.2.0")

	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, int32(1), requests.Load())
}

func TestDefaultStatePath(t *testing.T) {
	path, err := DefaultStatePath()

	require.NoError(t, err)
	assert.Equal(t, filepath.Join("morse", "update.json"), filepath.Join(filepath.Base(filepath.Dir(path)), filepath.Base(path)))
}
