package store

import "github.com/sss7526/morse/internal/drill"

// Opening says when a course opens: once the character course of its mode
// reaches Level.
type Opening struct {
	// Level is 0 for a course that is always open.
	Level int
	// Now is the character course's level.
	Now int
}

// Open reports whether the character course has reached Level.
func (o Opening) Open() bool { return o.Now >= o.Level }

// Opens returns when c opens.
func (f *File) Opens(c drill.Course) Opening {
	return Opening{
		Level: c.Material.Opens(base),
		Now:   f.Standing(drill.Course{Kind: c.Kind, Material: drill.Characters}).Level,
	}
}
