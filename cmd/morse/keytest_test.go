package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/testutil"
)

func TestKeytestCommand(t *testing.T) {
	calls := 0
	testutil.Swap(t, &runKeytest, func() error { calls++; return nil })
	assert.Equal(t, 0, run([]string{"keytest"}, &bytes.Buffer{}, &bytes.Buffer{}))
	assert.Equal(t, 1, calls)

	var stderr bytes.Buffer
	runKeytest = func() error { return errors.New("no terminal") }
	assert.Equal(t, 1, run([]string{"keytest"}, &bytes.Buffer{}, &stderr))
	assert.Equal(t, "morse keytest: no terminal\n", stderr.String())

	assert.Equal(t, 2, run([]string{"keytest", "extra"}, &bytes.Buffer{}, &bytes.Buffer{}))
}
