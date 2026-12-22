package drill

import (
	"fmt"
	"slices"

	"github.com/sss7526/morse/internal/enum"
)

// Course names one Koch course: a skill and the material it plays. Each
// course keeps its own level and statistics. A Course with no material stands
// for every course of its skill, for Name and for what a reset clears.
type Course struct {
	Skill    Skill
	Material Material
}

// Name names the course inside a sentence, as in "listen groups", or names
// the skill alone for a course without a material.
func (c Course) Name() string {
	if c.Material == "" {
		return string(c.Skill)
	}
	return string(c.Skill) + " " + c.Material.Name()
}

// ParseCourse returns the course of the skill and the material named, or an
// error when the program lacks either or the skill does not offer the
// material.
func ParseCourse(skill, material string) (Course, error) {
	s, err := ParseSkill(skill)
	if err != nil {
		return Course{}, err
	}
	m, err := enum.Parse("material", material, allMaterials())
	if err != nil {
		return Course{}, fmt.Errorf("drill: %w", err)
	}
	if offers := Offers(s); !slices.Contains(offers, m) {
		return Course{}, fmt.Errorf("drill: %s has no %s course; want %s", s, m, enum.Series(offers, "or"))
	}
	return Course{Skill: s, Material: m}, nil
}
