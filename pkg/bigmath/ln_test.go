package bigmath

import (
	"math"
	"math/big"
	"testing"
)

func Test_Ln(t *testing.T) {
	for _, prec := range precisions {
		t.Run("ln 2 at "+itoa(prec)+" bits", func(t *testing.T) {
			got, err := Ln(withPrec(prec), big.NewFloat(2))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertWithinULP(t, got, ln2Ref(prec+64), prec)
		})
	}

	for _, s := range []string{"0.3", "1.0001", "1.1", "1.5", "1.8", "3", "1e-30", "1e30"} {
		for _, prec := range precisions {
			t.Run("ln "+s+" at "+itoa(prec)+" bits round-trips through Exp", func(t *testing.T) {
				x := ref(s, prec)
				want, err := Ln(withPrec(prec+128), x)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				assertWithinULP(t, withPrec(prec+64).Set(Exp(withPrec(prec+256), want)), x, prec+64)
				got, err := Ln(withPrec(prec), x)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				assertWithinULP(t, got, want, prec)
			})
		}
	}

	t.Run("ln 1 is exactly 0", func(t *testing.T) {
		got, err := Ln(withPrec(256), big.NewFloat(1))
		if err != nil || got.Sign() != 0 || got.Prec() != 256 {
			t.Errorf("got %v (prec %d), err %v", got, got.Prec(), err)
		}
	})

	for _, x := range []float64{0.3, 1.0001, 1.1, 1.5, 1.8, 1e-20, 1e-30, 1e300} {
		t.Run("float64 spot check "+big.NewFloat(x).String(), func(t *testing.T) {
			got, err := Ln(withPrec(256), big.NewFloat(x))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			gotF, _ := got.Float64()
			want := math.Log(x)
			if math.Abs(gotF-want)/math.Abs(want) > 1e-15 {
				t.Errorf("got %v, want %v", gotF, want)
			}
		})
	}

	errs := []struct {
		name string
		x    *big.Float
	}{
		{"zero", big.NewFloat(0)},
		{"negative", big.NewFloat(-1)},
		{"+Inf", big.NewFloat(math.Inf(1))},
		{"-Inf", big.NewFloat(math.Inf(-1))},
	}
	for _, tt := range errs {
		t.Run("ln of "+tt.name+" is an error", func(t *testing.T) {
			if _, err := Ln(withPrec(256), tt.x); err == nil {
				t.Error("expected an error")
			}
		})
	}

	t.Run("ln(1 + 2^-200) survives the cancellation near 1", func(t *testing.T) {
		tiny := new(big.Float).SetMantExp(big.NewFloat(1), -200)
		x := withPrec(256).Add(big.NewFloat(1), tiny)
		want := withPrec(1024).Set(tiny)
		want.Sub(want, new(big.Float).SetMantExp(big.NewFloat(1), -401))
		want.Add(want, withPrec(1024).Quo(new(big.Float).SetMantExp(big.NewFloat(1), -600), big.NewFloat(3)))
		got, err := Ln(withPrec(256), x)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertWithinULP(t, got, want, 256)
	})

	for _, exp := range []int{math.MinInt32 + 1, math.MaxInt32} {
		t.Run("x at the edge of big.Float's exponent range", func(t *testing.T) {
			x := new(big.Float).SetMantExp(big.NewFloat(0.5), exp)
			got, err := Ln(withPrec(256), x)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := withPrec(320).Mul(ln2Ref(320), withPrec(320).SetInt64(int64(exp-1)))
			assertWithinULP(t, got, want, 256)
		})
	}

	t.Run("z may alias x", func(t *testing.T) {
		x := ref("3", 192)
		want, _ := Ln(withPrec(256), x)
		got, err := Ln(x, x)
		if err != nil || got != x || got.Cmp(want) != 0 {
			t.Errorf("got %v, want %v (err %v)", got, want, err)
		}
	})

	t.Run("precision 0 takes x's precision, and uses x's exact binary value", func(t *testing.T) {
		got, err := Ln(new(big.Float), big.NewFloat(0.3))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want, _ := Ln(withPrec(256), withPrec(256).SetFloat64(0.3))
		assertWithinULP(t, got, want, 53)
	})
}
