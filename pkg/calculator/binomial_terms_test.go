package calculator

import (
	"math/big"
	"testing"
	"time"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func Test_binomialTerms(t *testing.T) {
	tests := []struct {
		name     string
		p        string
		n        int64
		from, to int64
		exact    []string
		wantErr  bool
	}{
		{name: "It should match the factorial form across all terms", p: "0.3", n: 50, from: 0, to: 50},
		{name: "It should match the factorial form from a mid-range start", p: "0.3", n: 50, from: 20, to: 25},
		{name: "It should put all mass on 0 when p = 0", p: "0", n: 3, from: 0, to: 3, exact: []string{"1", "0", "0", "0"}},
		{name: "It should put all mass on n when p = 1", p: "1", n: 3, from: 0, to: 3, exact: []string{"0", "0", "0", "1"}},
		{name: "It should return a single 1 when n = 0", p: "0.5", n: 0, from: 0, to: 0, exact: []string{"1"}},
		{name: "It should reject p > 1", p: "1.1", n: 3, from: 0, to: 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := bu.StrToFloat(tt.p)
			terms, err := binomialTerms(p, tt.n, tt.from, tt.to)
			if (err != nil) != tt.wantErr {
				t.Fatalf("binomialTerms() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if want := int(tt.to - tt.from + 1); len(terms) != want {
				t.Fatalf("expected %d terms, got %d", want, len(terms))
			}
			for i := range terms {
				var want *big.Float
				if tt.exact != nil {
					want = bu.StrToFloat(tt.exact[i])
				} else {
					direct, err := CalculateBinomialProbability(p, tt.n, tt.from+int64(i))
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					want = &direct
				}
				assertRelClose(t, &terms[i], want, 200)
			}
		})
	}
}

func Test_binomialTerms_limit(t *testing.T) {
	t.Run("It should allow exactly 1,000,000 terms", func(t *testing.T) {
		terms, err := binomialTerms(bu.StrToFloat("1"), 999_999, 0, 999_999)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(terms) != 1_000_000 {
			t.Errorf("expected 1,000,000 terms, got %d", len(terms))
		}
	})
	t.Run("It should reject 1,000,001 terms", func(t *testing.T) {
		if _, err := binomialTerms(bu.StrToFloat("0.3"), 1_000_000, 0, 1_000_000); err == nil {
			t.Error("expected an error")
		}
	})
	t.Run("It should reject a CDF over the limit", func(t *testing.T) {
		if _, _, err := CumulativeBinomialProbability(bu.StrToFloat("0.3"), 5_000_000, 2_000_000); err == nil {
			t.Error("expected an error")
		}
	})
	t.Run("It should reject a two-tail p-value over the limit", func(t *testing.T) {
		if _, err := BinomialPValue(bu.StrToFloat("0.3"), 5_000_000, 10, "two"); err == nil {
			t.Error("expected an error")
		}
	})
}

func Test_sumTerms_tinyTailsAreFast(t *testing.T) {
	finishesWithin(t, 5*time.Second, func() {
		cumulative, _, err := CumulativeBinomialProbability(bu.StrToFloat("0.3"), 999_999, 999_999)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
			return
		}
		assertRelClose(t, &cumulative, bu.StrToFloat("1"), 200)
	})
}
