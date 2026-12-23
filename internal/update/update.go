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

// Checker finds out whether a release newer than Version is available.
type Checker struct {
	Version string
	URL     string
	Now     func() time.Time
	// Load returns when the last successful check ran and the latest release
	// it found, or a zero time before the first. Save keeps both for the next
	// Load.
	Load func() (checked time.Time, latest string, err error)
	Save func(checked time.Time, latest string) error
	// Failed, unless nil, receives each error Newer passes over.
	Failed func(error)
}

// Newer returns the latest release's version when it is newer than
// c.Version, or "". It asks c.URL only when Load returns no check from the
// last interval, and saves the answer of a successful request. After a failed
// request it answers from the last check. A Load or a Save that fails costs a
// request. A Version that is not semver never asks.
func (c Checker) Newer() string {
	if !semver.IsValid(c.Version) {
		return ""
	}
	checked, latest, err := c.Load()
	if err != nil {
		c.failed(err)
		checked, latest = time.Time{}, ""
	}
	now := c.Now()
	if age := now.Sub(checked); age < 0 || age >= interval {
		if tag, err := c.fetch(); err != nil {
			c.failed(err)
		} else {
			latest = tag
			if err := c.Save(now, latest); err != nil {
				c.failed(err)
			}
		}
	}
	if semver.IsValid(latest) && semver.Compare(latest, c.Version) > 0 {
		return latest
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

func (c Checker) failed(err error) {
	if c.Failed != nil {
		c.Failed(err)
	}
}
