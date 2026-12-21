// Package update asks GitHub whether a newer release of morse is available,
// and keeps a successful answer for a day.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/mod/semver"

	"github.com/sss7526/morse/internal/jsonfile"
)

// repository is morse's owner and name on GitHub.
const repository = "sss7526/morse"

// LatestURL is GitHub's API address for morse's newest release that is
// neither a draft nor a prerelease.
const LatestURL = "https://api.github.com/repos/" + repository + "/releases/latest"

// PageURL is the web page of morse's newest release.
const PageURL = "https://github.com/" + repository + "/releases/latest"

// interval is how long the answer of a successful check lasts.
const interval = 24 * time.Hour

// maxBody is the most of GitHub's answer fetch reads: 1 MiB, far above the
// size of a release's answer, so a broken server cannot fill memory.
const maxBody = 1 << 20

// timeout bounds the whole request. Tests replace it.
var timeout = 5 * time.Second

// state is what the state file keeps: when the last successful check ran
// and the latest release it found.
type state struct {
	Checked time.Time `json:"checked"`
	Latest  string    `json:"latest"`
}

// Checker finds out whether a release newer than Version is available.
type Checker struct {
	Version string
	URL     string
	// StatePath is the file that keeps the last check's answer. With "",
	// the checker keeps no state, so every call asks.
	StatePath string
	Now       func() time.Time
}

// Newer returns the latest release's version when it is newer than
// c.Version, or "". It asks c.URL only when the state holds no check from
// the last interval, and records the answer of a successful request. A
// failed request leaves the state alone and answers from it. A Version that
// is not semver never asks.
func (c Checker) Newer() string {
	if !semver.IsValid(c.Version) {
		return ""
	}
	st := c.load()
	now := c.Now()
	if age := now.Sub(st.Checked); age < 0 || age >= interval {
		if latest, err := c.fetch(); err == nil {
			st = state{Checked: now, Latest: latest}
			c.save(st)
		}
	}
	if semver.IsValid(st.Latest) && semver.Compare(st.Latest, c.Version) > 0 {
		return st.Latest
	}
	return ""
}

// fetch asks c.URL for the latest release and returns its tag. It fails
// when the request does, on a status other than 200 OK, on an answer it
// cannot decode, and on a tag that is not a semantic version.
func (c Checker) fetch() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "morse/"+c.Version)
	// http.DefaultClient honors the proxy environment variables.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("update: %s", resp.Status)
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&release); err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	if !semver.IsValid(release.TagName) {
		return "", fmt.Errorf("update: tag %q is not a semantic version", release.TagName)
	}
	return release.TagName, nil
}

// load returns the state on file; a missing or malformed file reads as no
// check.
func (c Checker) load() state {
	var st state
	if _, _, err := jsonfile.Read(c.StatePath, &st); err != nil {
		return state{}
	}
	return st
}

// save writes the state. A write that fails costs one more request at the
// next start.
func (c Checker) save(st state) {
	if c.StatePath == "" {
		return
	}
	_ = jsonfile.Write(c.StatePath, st)
}

// DefaultStatePath returns morse/update.json in the user cache directory.
func DefaultStatePath() (string, error) {
	path, err := jsonfile.CachePath("update.json")
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	return path, nil
}
