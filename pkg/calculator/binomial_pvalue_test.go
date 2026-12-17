package calculator

import (
	"math/big"
	"testing"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func Test_BinomialPValue(t *testing.T) {
	half := bu.StrToFloat("0.5")
	tests := []struct {
		name    string
		p       *big.Float
		n, k    int64
		tail    string
		want    string
		wantErr bool
	}{
		{
			name: "left tail k=1",
			p:    half, n: 3, k: 1, tail: "left",
			want: "0.5",
		},
		{
			name: "right tail k=1",
			p:    half, n: 3, k: 1, tail: "right",
			want: "0.875",
		},
		{
			name: "right tail k=0 returns 1",
			p:    half, n: 3, k: 0, tail: "right",
			want: "1.0",
		},
		{
			name: "two-tailed k=0",
			p:    half, n: 3, k: 0, tail: "two",
			want: "0.25",
		},
		{
			// p=0.9, n=1, k=1: left=1.0, right=0.9, two=2*0.9=1.8 → capped to 1
			name: "two-tailed capped at 1",
			p:    bu.StrToFloat("0.9"), n: 1, k: 1, tail: "two",
			want: "1.0",
		},
		{
			name: "invalid tail returns error",
			p:    half, n: 3, k: 1, tail: "center",
			wantErr: true,
		},
		{
			name: "p=0 right tail k=1 is 0",
			p:    bu.StrToFloat("0"), n: 3, k: 1, tail: "right",
			want: "0.0",
		},
		{
			name: "p=1 right tail k=2 is 1",
			p:    bu.StrToFloat("1"), n: 3, k: 2, tail: "right",
			want: "1.0",
		},
		{
			name: "p=1 left tail k=2 is 0",
			p:    bu.StrToFloat("1"), n: 3, k: 2, tail: "left",
			want: "0.0",
		},
		{
			name: "p > 1 returns error",
			p:    bu.StrToFloat("1.1"), n: 3, k: 1, tail: "left",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pval, err := BinomialPValue(tt.p, tt.n, tt.k, tt.tail)
			if (err != nil) != tt.wantErr {
				t.Fatalf("BinomialPValue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if compare := newCompare(&pval, tt.want); !compare.Equal() {
				t.Errorf("BinomialPValue() = %v, want %v", compare.ActualAsString, compare.Expected)
			}
		})
	}
}

func Test_BinomialPValue_tinyTails(t *testing.T) {
	half := bu.StrToFloat("0.5")
	want := bu.PrecFloat().SetMantExp(big.NewFloat(1), -300)
	tests := []struct {
		name string
		k    int64
		tail string
		want *big.Float
	}{
		{"It should give 0.5^300 for the right tail at k=n", 300, "right", want},
		{"It should give 2*0.5^300 for the two tail at k=n", 300, "two", bu.PrecFloat().Mul(bu.StrToFloat("2"), want)},
		{"It should give 0.5^300 for the left tail at k=0", 0, "left", want},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BinomialPValue(half, 300, tt.k, tt.tail)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Sign() <= 0 {
				t.Fatalf("expected a positive p-value, got %v", got.Text('g', 20))
			}
			assertRelClose(t, &got, tt.want, 200)
		})
	}
}

func Test_BinomialPValue_rightTailOnlySumsTheRightTail(t *testing.T) {
	// The left tail here would be 1,000,001 terms, over the limit; the right tail alone is 500,001.
	got, err := BinomialPValue(bu.StrToFloat("0.5"), 1_500_000, 1_000_000, "right")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Sign() <= 0 {
		t.Errorf("expected a positive p-value, got %v", got.Text('g', 10))
	}
}

func Test_nilAndInvalidP(t *testing.T) {
	t.Run("CalculateBinomialProbability rejects a nil p", func(t *testing.T) {
		if _, err := CalculateBinomialProbability(nil, 3, 1); err == nil {
			t.Error("expected an error")
		}
	})
	t.Run("CumulativeBinomialProbability rejects a nil p", func(t *testing.T) {
		if _, _, err := CumulativeBinomialProbability(nil, 3, 1); err == nil {
			t.Error("expected an error")
		}
	})
	for _, tail := range []string{"left", "right", "two"} {
		t.Run("BinomialPValue rejects a nil p for the "+tail+" tail", func(t *testing.T) {
			if _, err := BinomialPValue(nil, 3, 0, tail); err == nil {
				t.Error("expected an error")
			}
		})
		t.Run("BinomialPValue rejects p > 1 at k = 0 for the "+tail+" tail", func(t *testing.T) {
			if _, err := BinomialPValue(bu.StrToFloat("1.1"), 3, 0, tail); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
