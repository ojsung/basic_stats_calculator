package bigmath

import (
	"math"
	"math/big"
	"testing"
	"time"
)

var precisions = []uint{64, 256, 1024}

func Test_Exp(t *testing.T) {
	for _, prec := range precisions {
		t.Run("e at "+itoa(prec)+" bits", func(t *testing.T) {
			assertWithinULP(t, Exp(withPrec(prec), big.NewFloat(1)), eRef(prec+64), prec)
		})
	}

	for _, s := range []string{"0.3", "2.5", "10", "-7"} {
		for _, prec := range precisions {
			t.Run("e^"+s+" at "+itoa(prec)+" bits matches sqrt(e^2x)", func(t *testing.T) {
				x := ref(s, prec)
				twoX := withPrec(prec+64).Mul(x, big.NewFloat(2))
				want := withPrec(prec + 64).Sqrt(Exp(withPrec(prec+128), twoX))
				assertWithinULP(t, Exp(withPrec(prec), x), want, prec)
			})
		}
	}

	for _, x := range []float64{50, -30, 0.5} {
		t.Run("float64 spot check "+big.NewFloat(x).String(), func(t *testing.T) {
			got, _ := Exp(withPrec(256), big.NewFloat(x)).Float64()
			want := math.Exp(x)
			if math.Abs(got-want)/want > 1e-15 {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}

	exact := []struct {
		name string
		x    *big.Float
		want *big.Float
	}{
		{"e^0", big.NewFloat(0), big.NewFloat(1)},
		{"e^-0", big.NewFloat(math.Copysign(0, -1)), big.NewFloat(1)},
		{"e^+Inf", big.NewFloat(math.Inf(1)), big.NewFloat(math.Inf(1))},
		{"e^-Inf", big.NewFloat(math.Inf(-1)), big.NewFloat(0)},
		{"e^1e10 overflows", big.NewFloat(1e10), big.NewFloat(math.Inf(1))},
		{"e^-1e10 underflows", big.NewFloat(-1e10), big.NewFloat(0)},
		{"e^(2^(2^40)) overflows without hanging", new(big.Float).SetMantExp(big.NewFloat(1), 1<<40), big.NewFloat(math.Inf(1))},
	}
	for _, tt := range exact {
		t.Run(tt.name, func(t *testing.T) {
			got := Exp(withPrec(256), tt.x)
			if got.Cmp(tt.want) != 0 || got.Prec() != 256 {
				t.Errorf("got %v (prec %d), want %v", got, got.Prec(), tt.want)
			}
		})
	}

	for _, x := range []float64{1e6, -1e6} {
		t.Run("e^"+big.NewFloat(x).String()+" is finite with the right exponent", func(t *testing.T) {
			start := time.Now()
			got := Exp(withPrec(256), big.NewFloat(x))
			if time.Since(start) > 5*time.Second {
				t.Errorf("took %v", time.Since(start))
			}
			if got.IsInf() || got.Sign() <= 0 {
				t.Fatalf("got %v, want finite and positive", got)
			}
			if wantExp := x / math.Ln2; math.Abs(float64(got.MantExp(nil))-wantExp) > 2 {
				t.Errorf("binary exponent %d, want about %v", got.MantExp(nil), wantExp)
			}
		})
	}

	t.Run("z may alias x", func(t *testing.T) {
		x := ref("2.5", 192)
		want := Exp(withPrec(256), x)
		got := Exp(x, x)
		if got != x || got.Cmp(want) != 0 {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("precision 0 takes x's precision, and uses x's exact binary value", func(t *testing.T) {
		got := Exp(new(big.Float), big.NewFloat(0.3))
		want := Exp(withPrec(256), withPrec(256).SetFloat64(0.3))
		assertWithinULP(t, got, want, 53)
	})

	t.Run("1024-bit x rounds into a 64-bit z", func(t *testing.T) {
		x := ref("0.1", 960)
		assertWithinULP(t, Exp(withPrec(64), x), Exp(withPrec(1024), x), 64)
	})
}
