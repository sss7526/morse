package drill

import (
	"fmt"
	"slices"

	"github.com/sss7526/morse/internal/enum"
)

// Course names one Koch course: a mode and the material it plays. Each
// course keeps its own level and statistics. A Course with no material stands
// for every course of its mode, for Name and for what a reset clears.
type Course struct {
	Kind     Kind
	Material Material
}

// Name names the course inside a sentence, as in "listen groups", or names
// the mode alone for a course without a material.
func (c Course) Name() string {
	if c.Material == "" {
		return string(c.Kind)
	}
	return string(c.Kind) + " " + c.Material.Name()
}

// ParseCourse returns the course of the mode and the material named, or an
// error when the program lacks either or the mode does not offer the
// material.
func ParseCourse(mode, material string) (Course, error) {
	k, err := ParseKind(mode)
	if err != nil {
		return Course{}, err
	}
	m, err := enum.Parse("material", material, allMaterials())
	if err != nil {
		return Course{}, fmt.Errorf("drill: %w", err)
	}
	if offers := Offers(k); !slices.Contains(offers, m) {
		return Course{}, fmt.Errorf("drill: %s has no %s course; want %s", k, m, enum.Series(offers, "or"))
	}
	return Course{Kind: k, Material: m}, nil
}
