package calculator

import (
	"math/big"
	"testing"
	"time"

	"github.com/ojsung/basic_stats_calculator/pkg/bigmath"
	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func finishesWithin(t *testing.T, limit time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("did not finish within %v", limit)
	}
}

func factorialFormRef(p *big.Float, n, k int64) *big.Float {
	const prec = 1024
	q := new(big.Float).SetPrec(prec).Sub(big.NewFloat(1), p)
	pPowK, _ := bigmath.IntPow(new(big.Float).SetPrec(prec), p, big.NewInt(k))
	qPow, _ := bigmath.IntPow(new(big.Float).SetPrec(prec), q, big.NewInt(n-k))
	result := new(big.Float).SetPrec(prec).SetInt(new(big.Int).Binomial(n, k))
	return result.Mul(result, pPowK).Mul(result, qPow)
}

func Test_CalculateBinomialProbability_matchesFactorialForm(t *testing.T) {
	tests := []struct {
		name string
		p    string
		n, k int64
	}{
		{"p=0.3, n=1000, k=300", "0.3", 1000, 300},
		{"p=0.3, n=1000, k=0", "0.3", 1000, 0},
		{"p=0.999, n=2000, k=1999", "0.999", 2000, 1999},
		{"p=1e-60, n=1000, k=0", "1e-60", 1000, 0},
		{"p=1e-60, n=1000, k=2", "1e-60", 1000, 2},
		{"p=0.5, n=3, k=1", "0.5", 3, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := bu.StrToFloat(tt.p)
			got, err := CalculateBinomialProbability(p, tt.n, tt.k)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertRelClose(t, &got, factorialFormRef(p, tt.n, tt.k), 250)
		})
	}
}

func Test_CalculateBinomialProbability_hugeN(t *testing.T) {
	t.Run("n = 5,000,000, k = 0 is q^n and is fast", func(t *testing.T) {
		p := bu.StrToFloat("0.3")
		finishesWithin(t, 2*time.Second, func() {
			got, err := CalculateBinomialProbability(p, 5_000_000, 0)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			want, _ := bigmath.IntPow(new(big.Float).SetPrec(512), bu.StrToFloat("0.7"), big.NewInt(5_000_000))
			assertRelClose(t, &got, want, 250)
		})
	})

	for _, tt := range []struct {
		name string
		n, k int64
	}{
		{"n = 5,000,000, k = n/2", 5_000_000, 2_500_000},
		{"n = 2^62, k = 2^61", 1 << 62, 1 << 61},
		{"n = 2^63-1, k = 2^62", 1<<63 - 1, 1 << 62},
	} {
		t.Run(tt.name+": P(k+1)/P(k) = (n-k)/(k+1) · p/q", func(t *testing.T) {
			p := bu.StrToFloat("0.5")
			finishesWithin(t, 2*time.Second, func() {
				atK, err := CalculateBinomialProbability(p, tt.n, tt.k)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
					return
				}
				next, _ := CalculateBinomialProbability(p, tt.n, tt.k+1)
				if atK.Sign() <= 0 {
					t.Errorf("expected a positive probability, got %v", atK.Text('g', 10))
					return
				}
				ratio := new(big.Float).SetPrec(512).Quo(&next, &atK)
				want := new(big.Float).SetPrec(512).SetInt64(tt.n - tt.k)
				want.Quo(want, new(big.Float).SetPrec(512).SetInt64(tt.k+1))
				assertRelClose(t, ratio, want, 240)
			})
		})
	}
}

func Test_CalculateBinomialProbability_tinyPIsFast(t *testing.T) {
	p, _ := new(big.Float).SetString("1e-600000000")
	finishesWithin(t, 2*time.Second, func() {
		got, err := CalculateBinomialProbability(p, 10, 0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
			return
		}
		assertRelClose(t, &got, bu.StrToFloat("1"), 250)
	})
}
