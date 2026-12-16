package bigmath

import (
	"math/big"
	"testing"
)

func Test_Euler(t *testing.T) {
	for _, prec := range precisions {
		t.Run("e at "+itoa(prec)+" bits", func(t *testing.T) {
			assertWithinULP(t, Euler(withPrec(prec)), eRef(prec+64), prec)
		})
	}

	t.Run("calling it twice gives the same answer", func(t *testing.T) {
		first := Euler(withPrec(256))
		if second := Euler(withPrec(256)); first.Cmp(second) != 0 {
			t.Errorf("first %v, second %v", first, second)
		}
	})

	t.Run("precision 0 means 64 bits", func(t *testing.T) {
		assertWithinULP(t, Euler(new(big.Float)), eRef(128), 64)
	})
}
