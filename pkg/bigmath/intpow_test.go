package bigmath

import (
	"math"
	"math/big"
	"testing"
	"time"
)

func Test_IntPow(t *testing.T) {
	exactBinary999 := withPrec(1024).SetFloat64(0.999)
	want999 := withPrec(1024).SetInt64(1)
	for range 1000 {
		want999.Mul(want999, exactBinary999)
	}

	tests := []struct {
		name  string
		zPrec uint
		x     *big.Float
		n     int64
		want  *big.Float
		prec  uint
	}{
		{"3^15", 256, big.NewFloat(3), 15, big.NewFloat(14348907), 256},
		{"0.8^5", 256, ref("0.8", 256), 5, ref("0.32768", 256), 256},
		{"negative exponent", 256, big.NewFloat(2), -2, big.NewFloat(0.25), 256},
		{"negative non-dyadic", 256, big.NewFloat(3), -3, withPrec(320).Quo(big.NewFloat(1), big.NewFloat(27)), 256},
		{"x^0", 256, big.NewFloat(0), 0, big.NewFloat(1), 256},
		{"53-bit base into 256-bit z", 256, big.NewFloat(0.999), 1000, want999, 256},
		{"precision 0 inherits from x", 0, withPrec(256).SetFloat64(0.5), 3, big.NewFloat(0.125), 256},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IntPow(withPrec(tt.zPrec), tt.x, big.NewInt(tt.n))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertWithinULP(t, got, tt.want, tt.prec)
		})
	}

	t.Run("zero to a negative power is an error", func(t *testing.T) {
		if _, err := IntPow(withPrec(256), big.NewFloat(0), big.NewInt(-1)); err == nil {
			t.Error("expected an error")
		}
	})

	huge := new(big.Int).Lsh(big.NewInt(1), 1<<26)
	hugeOdd := new(big.Int).Add(huge, big.NewInt(1))
	hugeNeg := new(big.Int).Neg(huge)
	saturating := []struct {
		name string
		x    *big.Float
		n    *big.Int
		want *big.Float
	}{
		{"1^huge", big.NewFloat(1), huge, big.NewFloat(1)},
		{"(-1)^huge even", big.NewFloat(-1), huge, big.NewFloat(1)},
		{"(-1)^huge odd", big.NewFloat(-1), hugeOdd, big.NewFloat(-1)},
		{"1.5^huge overflows", big.NewFloat(1.5), huge, big.NewFloat(math.Inf(1))},
		{"(-1.5)^huge odd overflows negative", big.NewFloat(-1.5), hugeOdd, big.NewFloat(math.Inf(-1))},
		{"0.5^huge underflows", big.NewFloat(0.5), huge, big.NewFloat(0)},
		{"2^-huge underflows", big.NewFloat(2), hugeNeg, big.NewFloat(0)},
		{"0.5^-huge overflows", big.NewFloat(0.5), hugeNeg, big.NewFloat(math.Inf(1))},
	}
	for _, tt := range saturating {
		t.Run(tt.name+" finishes quickly", func(t *testing.T) {
			start := time.Now()
			got, err := IntPow(withPrec(64), tt.x, tt.n)
			if elapsed := time.Since(start); elapsed > time.Second {
				t.Errorf("took %v", elapsed)
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Cmp(tt.want) != 0 || got.Prec() != 64 {
				t.Errorf("got %v (prec %d), want %v", got, got.Prec(), tt.want)
			}
		})
	}

	t.Run("z may alias x", func(t *testing.T) {
		x := withPrec(256).SetInt64(2)
		got, err := IntPow(x, x, big.NewInt(10))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != x || got.Cmp(big.NewFloat(1024)) != 0 {
			t.Errorf("got %v, want 1024 written into x", got)
		}
	})
}

func Test_IntPow_manySquaringsNearOne(t *testing.T) {
	x := withPrec(53).Add(big.NewFloat(1), new(big.Float).SetMantExp(big.NewFloat(1), -52))
	n := new(big.Int).Lsh(big.NewInt(1), 80)
	lnX, err := Ln(withPrec(512), x)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Exp(withPrec(320), lnX.Mul(lnX, new(big.Float).SetInt(n)))
	got, err := IntPow(withPrec(256), x, n)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertWithinULP(t, got, want, 256)
}
