package store

import "github.com/sss7526/morse/internal/drill"

// Opening says when a course opens: once the character course of its skill
// reaches Level.
type Opening struct {
	// Level is 0 for a course that is open whatever the character course's
	// level.
	Level int
	// Now is the character course's level.
	Now int
}

// Open reports whether the character course has reached Level.
func (o Opening) Open() bool { return o.Now >= o.Level }

// Opens returns when c opens. A course that holds an answer stays open,
// whatever a reset has made of the character course's level.
func (p *Progress) Opens(c drill.Course) Opening {
	if p.Started(c) {
		return Opening{}
	}
	return Opening{
		Level: c.Material.Opens(base),
		Now:   p.Standing(drill.Course{Skill: c.Skill, Material: drill.Characters}).Level,
	}
}
