// Package store saves settings, training progress and every answer in the
// user's config directory, starts drill sessions from that progress, and says
// when a course opens.
package store

import (
	"fmt"

	"github.com/sss7526/morse/internal/jsonfile"
)

// configPath is jsonfile.Path with the package's error prefix.
func configPath(name string) (string, error) {
	path, err := jsonfile.Path(name)
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return path, nil
}

// checkVersion refuses a file at path whose format version got is not
// want, naming a missing version field as such.
func checkVersion(path string, got, want int) error {
	if got == 0 {
		return fmt.Errorf("store: %s: no version field", path)
	}
	if got != want {
		return fmt.Errorf("store: %s: format version %d, want %d", path, got, want)
	}
	return nil
}
