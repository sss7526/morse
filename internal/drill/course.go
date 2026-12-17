package drill

import (
	"fmt"
	"strings"

	"github.com/sss7526/morse/internal/enum"
)

// ParseKind returns the mode named name.
func ParseKind(name string) (Kind, error) {
	k, err := enum.Parse("mode", name, Kinds)
	if err != nil {
		return "", fmt.Errorf("drill: %w", err)
	}
	return k, nil
}

// Course names one Koch course: a mode and the material it plays. Each
// course keeps its own level and statistics. A Course with no material
// stands for the characters course in Key, and for every course of its
// mode in Name and in store's Clear.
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

// Name names the course inside a sentence, as in "listen groups", or names
// the mode alone for a course without a material.
func (c Course) Name() string {
	if c.Material == "" {
		return string(c.Kind)
	}
	return string(c.Kind) + " " + c.Material.Name()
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
