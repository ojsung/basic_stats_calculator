package calculator

import (
	"math/big"
	"testing"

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
