package main

import (
	"flag"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEverySettingFlagApplies(t *testing.T) {
	for _, training := range []bool{false, true} {
		fs := flag.NewFlagSet("morse", flag.ContinueOnError)
		f := addSettingFlags(fs, training)
		var flags []string
		fs.VisitAll(func(fl *flag.Flag) { flags = append(flags, fl.Name) })

		assert.ElementsMatch(t, flags, slices.Collect(maps.Keys(f.apply)), "training %t", training)
	}
}
