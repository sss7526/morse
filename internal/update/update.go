// Package update asks GitHub whether a newer release of morse is out, at
// most once a day.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/mod/semver"
)

// LatestURL is GitHub's API address for morse's newest release that is
// neither a draft nor a prerelease.
const LatestURL = "https://api.github.com/repos/sss7526/morse/releases/latest"

// PageURL is the web page of morse's newest release.
const PageURL = "https://github.com/sss7526/morse/releases/latest"

// Interval is how long the answer of a successful check lasts.
const Interval = 24 * time.Hour

const (
	defaultTimeout = 5 * time.Second
	maxBody        = 1 << 20
)

// Checker finds out whether a release newer than Version is out.
type Checker struct {
	// Version is the running build's version.
	Version string
	URL     string
	// Client nil uses http.DefaultClient, which honors the proxy
	// environment variables.
	Client *http.Client
	// Timeout bounds the whole request; zero means 5 seconds.
	Timeout time.Duration
	// StatePath is the file that keeps the last check's answer. With "",
	// reading and writing it fail, so every call asks.
	StatePath string
	Now       func() time.Time
}

type state struct {
	Checked time.Time `json:"checked"`
	Latest  string    `json:"latest"`
}

// Newer returns the latest release's version when it is newer than
// c.Version, or "". It asks c.URL only when the state holds no check from
// the last Interval, and records the answer of a successful request. A
// failed request leaves the state alone and answers from it. A Version that
// is not semver never asks.
func (c Checker) Newer() string {
	if !semver.IsValid(c.Version) {
		return ""
	}
	st := c.load()
	now := c.Now()
	if age := now.Sub(st.Checked); age < 0 || age >= Interval {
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

func (c Checker) fetch() (string, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "morse/"+c.Version)
	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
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
	data, err := os.ReadFile(c.StatePath)
	if err != nil || json.Unmarshal(data, &st) != nil {
		return state{}
	}
	return st
}

// save writes the state. A write that fails or tears costs one more request
// at the next start.
func (c Checker) save(st state) {
	data, err := json.Marshal(st)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(c.StatePath), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(c.StatePath, data, 0o600)
}

// DefaultStatePath returns morse/update.json in the user cache directory.
func DefaultStatePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	return filepath.Join(dir, "morse", "update.json"), nil
}
