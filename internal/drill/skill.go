package drill

import (
	"fmt"
	"strings"

	"github.com/sss7526/morse/internal/enum"
)

// Skills lists the skills in menu order.
var Skills = []Skill{Listen, Read, Flash, Send}

// Skill is a way of using Morse that a drill trains.
type Skill string

const (
	// Listen plays a character and asks for its key.
	Listen Skill = "listen"
	// Read shows a character's code and asks for its key.
	Read Skill = "read"
	// Flash blinks a character's code as light and asks for its key.
	Flash Skill = "flash"
	// Send shows a character and asks for its code on a key or paddle.
	Send Skill = "send"
)

// Label returns the skill's display name.
func (s Skill) Label() string {
	return strings.ToUpper(string(s[:1])) + string(s[1:])
}

// ParseSkill returns the skill named name.
func ParseSkill(name string) (Skill, error) {
	s, err := enum.Parse("skill", name, Skills)
	if err != nil {
		return "", fmt.Errorf("drill: %w", err)
	}
	return s, nil
}
