package bigmath

import (
	"math"
	"math/big"
	"testing"
)

func Test_FloatPow(t *testing.T) {
	exact := []struct {
		name string
		x, y *big.Float
		want *big.Float
	}{
		{"2^100", big.NewFloat(2), big.NewFloat(100), new(big.Float).SetMantExp(big.NewFloat(1), 100)},
		{"1.5^2", big.NewFloat(1.5), big.NewFloat(2), big.NewFloat(2.25)},
		{"(-2)^3", big.NewFloat(-2), big.NewFloat(3), big.NewFloat(-8)},
		{"x^0", big.NewFloat(7.25), big.NewFloat(0), big.NewFloat(1)},
		{"0^2", big.NewFloat(0), big.NewFloat(2), big.NewFloat(0)},
		{"0^0.5", big.NewFloat(0), big.NewFloat(0.5), big.NewFloat(0)},
		{"+Inf^2.5", big.NewFloat(math.Inf(1)), big.NewFloat(2.5), big.NewFloat(math.Inf(1))},
		{"+Inf^-2.5", big.NewFloat(math.Inf(1)), big.NewFloat(-2.5), big.NewFloat(0)},
		{"1^(2^(2^20)) doesn't hang", big.NewFloat(1), new(big.Float).SetMantExp(big.NewFloat(1), 1<<20), big.NewFloat(1)},
		{"(-1.5)^(2^(2^20)) overflows without hanging", big.NewFloat(-1.5), new(big.Float).SetMantExp(big.NewFloat(1), 1<<20), big.NewFloat(math.Inf(1))},
	}
	for _, tt := range exact {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FloatPow(withPrec(256), tt.x, tt.y)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Cmp(tt.want) != 0 || got.Prec() != 256 {
				t.Errorf("got %v (prec %d), want %v", got, got.Prec(), tt.want)
			}
		})
	}

	for _, s := range []string{"2", "0.3", "1e10"} {
		for _, prec := range precisions {
			t.Run(s+"^0.5 at "+itoa(prec)+" bits matches Sqrt", func(t *testing.T) {
				x := ref(s, prec)
				got, err := FloatPow(withPrec(prec), x, big.NewFloat(0.5))
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				assertWithinULP(t, got, withPrec(prec+64).Sqrt(x), prec)
			})
		}
	}

	t.Run("2^1.5 is 2·sqrt(2)", func(t *testing.T) {
		got, err := FloatPow(withPrec(256), big.NewFloat(2), big.NewFloat(1.5))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := withPrec(320).Sqrt(withPrec(320).SetInt64(2))
		assertWithinULP(t, got, want.Mul(want, big.NewFloat(2)), 256)
	})

	t.Run("2^1000000000.5 keeps full precision when y·ln x is large", func(t *testing.T) {
		got, err := FloatPow(withPrec(256), big.NewFloat(2), big.NewFloat(1000000000.5))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := withPrec(320).Sqrt(withPrec(320).SetInt64(2))
		assertWithinULP(t, got, want.SetMantExp(want, 1000000000), 256)
	})

	errs := []struct {
		name string
		x, y *big.Float
	}{
		{"0^-1", big.NewFloat(0), big.NewFloat(-1)},
		{"0^-0.5", big.NewFloat(0), big.NewFloat(-0.5)},
		{"(-2)^0.5", big.NewFloat(-2), big.NewFloat(0.5)},
		{"2^+Inf", big.NewFloat(2), big.NewFloat(math.Inf(1))},
		{"1^-Inf", big.NewFloat(1), big.NewFloat(math.Inf(-1))},
	}
	for _, tt := range errs {
		t.Run(tt.name+" is an error", func(t *testing.T) {
			if _, err := FloatPow(withPrec(256), tt.x, tt.y); err == nil {
				t.Error("expected an error")
			}
		})
	}

	t.Run("precision 0 takes the larger of x's and y's", func(t *testing.T) {
		got, err := FloatPow(new(big.Float), withPrec(64).SetInt64(2), withPrec(256).SetFloat64(1.5))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Prec() != 256 {
			t.Errorf("got precision %d, want 256", got.Prec())
		}
	})

	t.Run("z may alias x", func(t *testing.T) {
		x := ref("2", 192)
		want, _ := FloatPow(withPrec(256), x, big.NewFloat(1.5))
		got, err := FloatPow(x, x, big.NewFloat(1.5))
		if err != nil || got != x || got.Cmp(want) != 0 {
			t.Errorf("got %v, want %v (err %v)", got, want, err)
		}
	})

	t.Run("z may alias y", func(t *testing.T) {
		y := ref("1.5", 192)
		want, _ := FloatPow(withPrec(256), big.NewFloat(2), y)
		got, err := FloatPow(y, big.NewFloat(2), y)
		if err != nil || got != y || got.Cmp(want) != 0 {
			t.Errorf("got %v, want %v (err %v)", got, want, err)
		}
	})
}
