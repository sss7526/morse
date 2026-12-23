package update

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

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

func tagged(tag string) string { return `{"tag_name":"` + tag + `"}` }

// state holds the last check a Checker saved.
type state struct {
	checked time.Time
	latest  string
	err     error
}

func (s *state) load() (time.Time, string, error) { return s.checked, s.latest, s.err }

func (s *state) save(checked time.Time, latest string) error {
	s.checked, s.latest = checked, latest
	return s.err
}

func checker(url, version string, s *state) Checker {
	return Checker{Version: version, URL: url, Now: func() time.Time { return testutil.T0 }, Load: s.load, Save: s.save}
}

func TestNewerFindsANewerRelease(t *testing.T) {
	var header http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		_, _ = w.Write([]byte(tagged("v0.3.0")))
	}))
	defer srv.Close()
	var saved state

	assert.Equal(t, "v0.3.0", checker(srv.URL, "v0.2.0", &saved).Newer())

	assert.Equal(t, "application/vnd.github+json", header.Get("Accept"))
	assert.Equal(t, "2022-11-28", header.Get("X-GitHub-Api-Version"))
	assert.Equal(t, "morse/v0.2.0", header.Get("User-Agent"))
	assert.Equal(t, state{checked: testutil.T0, latest: "v0.3.0"}, saved)
}

func TestNewerIgnoresOlderAndEqual(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.1.0"} {
		srv, _ := release(t, http.StatusOK, tagged(tag))
		assert.Empty(t, checker(srv.URL, "v0.2.0", &state{}).Newer(), tag)
	}
}

func TestNewerSkipsADevelBuild(t *testing.T) {
	srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))

	assert.Empty(t, checker(srv.URL, "devel", &state{}).Newer())
	assert.Zero(t, requests.Load())
}

func TestNewerCountsAPseudoVersion(t *testing.T) {
	const pseudo = "v0.2.1-0.20261216183410-368dfe7ffc03"
	for tag, want := range map[string]string{"v0.2.0": "", "v0.2.1": "v0.2.1"} {
		srv, _ := release(t, http.StatusOK, tagged(tag))
		assert.Equal(t, want, checker(srv.URL, pseudo, &state{}).Newer(), tag)
	}
}

func TestNewerUsesAFreshState(t *testing.T) {
	for checked, asks := range map[time.Time]bool{
		testutil.T0.Add(-time.Hour):                  false,
		testutil.T0.Add(-24*time.Hour + time.Second): false,
		testutil.T0.Add(-24 * time.Hour):             true,
		testutil.T0.Add(24 * time.Hour):              true,
		testutil.T0.Add(-30 * 24 * time.Hour):        true,
	} {
		srv, requests := release(t, http.StatusOK, tagged("v0.4.0"))
		saved := state{checked: checked, latest: "v0.3.0"}

		got := checker(srv.URL, "v0.2.0", &saved).Newer()

		if asks {
			assert.Equal(t, int32(1), requests.Load(), checked)
			assert.Equal(t, "v0.4.0", got, checked)
			assert.Equal(t, state{checked: testutil.T0, latest: "v0.4.0"}, saved, checked)
		} else {
			assert.Zero(t, requests.Load(), checked)
			assert.Equal(t, "v0.3.0", got, checked)
		}
	}
}

func TestNewerFailuresGiveNoNotice(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	big := `{"pad":"` + strings.Repeat("x", maxBody) + `","tag_name":"v0.3.0"}`
	urls := map[string]string{"closed server": closed.URL}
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

	for name, url := range urls {
		var saved state
		assert.Empty(t, checker(url, "v0.2.0", &saved).Newer(), name)
		assert.Zero(t, saved, name)

		stale := state{checked: testutil.T0.Add(-48 * time.Hour), latest: "v0.2.5"}
		saved = stale
		assert.Equal(t, "v0.2.5", checker(url, "v0.2.0", &saved).Newer(), "%s: the saved version still shows", name)
		assert.Equal(t, stale, saved, name)
	}
}

func TestNewerGivesUpOnASlowServer(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
		_, _ = w.Write([]byte(tagged("v0.3.0")))
	}))
	defer slow.Close()
	testutil.Swap(t, &timeout, 50*time.Millisecond)
	var saved state

	assert.Empty(t, checker(slow.URL, "v0.2.0", &saved).Newer())
	assert.Zero(t, saved)
}

func TestNewerAsksWhenTheStateFails(t *testing.T) {
	srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))
	c := checker(srv.URL, "v0.2.0", &state{checked: testutil.T0, latest: "v9.0.0", err: errors.New("disk full")})

	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, int32(1), requests.Load())
}

func TestUpdateCheckLastsADay(t *testing.T) {
	srv, requests := release(t, http.StatusOK, tagged("v0.3.0"))
	c := checker(srv.URL, "v0.2.0", &state{})
	now := testutil.T0
	c.Now = func() time.Time { return now }

	assert.Equal(t, "v0.3.0", c.Newer())
	now = now.Add(24*time.Hour - time.Second)
	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, int32(1), requests.Load())
	now = now.Add(time.Second)
	assert.Equal(t, "v0.3.0", c.Newer())
	assert.Equal(t, int32(2), requests.Load())
}

func TestNewerReportsWhatItPassesOver(t *testing.T) {
	broken, _ := release(t, http.StatusBadGateway, "")
	unsaved := state{err: errors.New("disk full")}
	good, _ := release(t, http.StatusOK, tagged("v0.3.0"))
	for name, tc := range map[string]struct {
		url  string
		s    *state
		want []string
	}{
		"fetch":         {broken.URL, &state{}, []string{"update: 502 Bad Gateway"}},
		"load and save": {good.URL, &unsaved, []string{"disk full", "disk full"}},
	} {
		var got []string
		c := checker(tc.url, "v0.2.0", tc.s)
		c.Failed = func(err error) { got = append(got, err.Error()) }
		c.Newer()
		assert.Equal(t, tc.want, got, name)
	}
}
