package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAlign(t *testing.T) {
	tests := []struct {
		name  string
		typed string
		want  string
	}{
		{"exact copy", "KMRSU", "KK MM RR SS UU"},
		{"missed character", "KMSU", "KK MM R_ SS UU"},
		{"wrong character", "KMRXU", "KK MM RR SX UU"},
		{"swapped pair takes the alignment with more matches", "KMSRU", "KK MM R_ SS _R UU"},
		{"extra character beside a missed one", "KXMRS", "KK _X MM RR SS U_"},
		{"two wrong characters", "KMEEU", "KK MM RE SE UU"},
		{"empty answer", "", "K_ M_ R_ S_ U_"},
		{"first character missed", "MRSU", "K_ MM RR SS UU"},
		{"last character missed", "KMRS", "KK MM RR SS U_"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, columns(align([]rune("KMRSU"), []rune(tt.typed))))
		})
	}
}

func TestAlignBreaksTies(t *testing.T) {
	// K wrong and M missed ties with K missed and M wrong.
	assert.Equal(t, "KE M_", columns(align([]rune("KM"), []rune("E"))), "a wrong character goes before a missed one")
	// K missed and typed after M ties with M typed before K and M missed.
	assert.Equal(t, "K_ MM _K", columns(align([]rune("KM"), []rune("MK"))), "a missed character goes before an extra one")
	assert.Equal(t, "KM", columns(align([]rune("K"), []rune("M"))), "one wrong character costs less than a missed and an extra one")
}
