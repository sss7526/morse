package drill

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dustin/go-humanize/english"
)

// ParseKind returns the mode named name.
func ParseKind(name string) (Kind, error) {
	if k := Kind(name); slices.Contains(Kinds, k) {
		return k, nil
	}
	names := make([]string, len(Kinds))
	for i, k := range Kinds {
		names[i] = string(k)
	}
	return "", fmt.Errorf("drill: unknown mode %q, want %s", name, english.WordSeries(names, "or"))
}

// Course names one Koch course: a mode and the material it plays. Each
// course keeps its own level and statistics.
type Course struct {
	Kind     Kind
	Material Material
}

// Key returns the course's key in the progress file: the mode alone for
// characters, so files from before materials load unchanged, or the mode and
// material joined by a colon, as in "listen:groups".
func (c Course) Key() string {
	if c.Material == "" || c.Material == Characters {
		return string(c.Kind)
	}
	return string(c.Kind) + ":" + string(c.Material)
}

// ParseCourse reads a key that Key wrote.
func ParseCourse(key string) (Course, error) {
	name, material, found := strings.Cut(key, ":")
	kind, err := ParseKind(name)
	if err != nil {
		return Course{}, err
	}
	c := Course{Kind: kind, Material: Characters}
	if found {
		if c.Material, err = ParseMaterial(material); err != nil {
			return Course{}, err
		}
		if c.Material == Characters {
			return Course{}, fmt.Errorf("drill: course key %q names characters, which take the mode alone", key)
		}
	}
	return c, nil
}
