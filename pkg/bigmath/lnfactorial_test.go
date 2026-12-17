package bigmath

import (
	"math/big"
	"testing"
)

func lnFactorialRef(n int64, prec uint) *big.Float {
	exact := new(big.Float).SetPrec(prec + 64).SetInt(new(big.Int).MulRange(1, n))
	if n < 2 {
		return withPrec(prec)
	}
	lnExact, _ := Ln(withPrec(prec), exact)
	return lnExact
}

func Test_LnFactorial(t *testing.T) {
	for _, prec := range precisions {
		for _, n := range []int64{0, 1, 2, 5, 20, 100, 300, 400, 1000, 1500, 5000} {
			t.Run("ln("+itoa(uint(n))+"!) at "+itoa(prec)+" bits", func(t *testing.T) {
				got, err := LnFactorial(withPrec(prec), n)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				assertWithinULP(t, got, lnFactorialRef(n, prec+64), prec)
			})
		}
	}

	for _, n := range []int64{1_000_000_000_000, 1 << 62, 1<<63 - 1} {
		t.Run("ln(n!) - ln((n-1)!) = ln(n) for n = "+itoa(uint(n)), func(t *testing.T) {
			const prec = 256
			whole, _ := LnFactorial(withPrec(prec+128), n)
			previous, _ := LnFactorial(withPrec(prec+128), n-1)
			diff := withPrec(prec).Sub(whole, previous)
			lnN, _ := Ln(withPrec(prec+64), new(big.Float).SetInt64(n))
			assertWithinULP(t, diff, lnN, prec)
		})
	}

	t.Run("precision 0 means 64 bits", func(t *testing.T) {
		got, _ := LnFactorial(new(big.Float), 1000)
		assertWithinULP(t, got, lnFactorialRef(1000, 128), 64)
	})

	t.Run("it returns an error for negative n", func(t *testing.T) {
		if _, err := LnFactorial(withPrec(64), -1); err == nil {
			t.Error("expected an error")
		}
	})
}
