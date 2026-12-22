package drill

// Course names one Koch course: a mode and the material it plays. Each
// course keeps its own level and statistics. A Course with no material
// stands for every course of its mode in Name and in store's Clear.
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
