package main

import (
	"flag"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEverySettingFlagApplies(t *testing.T) {
	for _, keying := range []bool{false, true} {
		fs := flag.NewFlagSet("morse", flag.ContinueOnError)
		f := addSettingFlags(fs, keying)
		var flags []string
		fs.VisitAll(func(fl *flag.Flag) {
			if fl.Name != "settings" {
				flags = append(flags, fl.Name)
			}
		})

		assert.ElementsMatch(t, flags, slices.Collect(maps.Keys(f.apply)), "keying %t", keying)
	}
}
