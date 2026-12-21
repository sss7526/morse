// Package jsonfile finds, reads, writes and locks the JSON files the
// trainer keeps between runs.
package jsonfile

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Path returns morse/name under os.UserConfigDir.
func Path(name string) (string, error) { return under(os.UserConfigDir, name) }

// CachePath returns morse/name under os.UserCacheDir.
func CachePath(name string) (string, error) { return under(os.UserCacheDir, name) }

// Read decodes the JSON file at path into v, reports whether the file
// exists, and returns the file's contents for Unknown. A missing file leaves
// v as it was and returns no error. An error from decoding names the path.
func Read(path string, v any) (data []byte, found bool, err error) {
	data, err = os.ReadFile(path) // #nosec G304 -- the path is the user's own file.
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return data, true, fmt.Errorf("%s: %w", path, err)
	}
	return data, true, nil
}

// Unknown returns the first member of the JSON object in data that Read
// leaves out of a T, with a dot between nested names, as materials.lisen.
// data is a file's contents as Read returns them. Unknown finds none in data
// it cannot decode, which Read reports.
func Unknown[T any](data []byte) (name string, found bool) {
	// The v1 options match names as Read does, across case alone, where
	// encoding/json/v2 matches exactly or, told to ignore case, across
	// underscores and dashes as well. Legacy errors carry no JSONPointer.
	err := jsonv2.Unmarshal(data, new(T), json.DefaultOptionsV1(),
		json.ReportErrorsWithLegacySemantics(false), jsonv2.RejectUnknownMembers(true))
	if serr, ok := errors.AsType[*jsonv2.SemanticError](err); ok && errors.Is(serr.Err, jsonv2.ErrUnknownName) {
		return strings.Join(slices.Collect(serr.JSONPointer.Tokens()), "."), true
	}
	return "", false
}

// Write writes v to path as indented JSON through a temporary file in the
// same directory and a rename, so a crash mid-write leaves the previous
// file intact. It makes the directory, readable by the user alone, when it
// is missing.
func Write(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	dir, err := makeDir(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func under(dir func() (string, error), name string) (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "morse", name), nil
}

// makeDir makes the directory that holds path, readable by the user alone,
// when it is missing, and returns it.
func makeDir(path string) (dir string, err error) {
	dir = filepath.Dir(path)
	return dir, os.MkdirAll(dir, 0o700)
}
