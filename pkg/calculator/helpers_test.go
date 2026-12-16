package calculator

import (
	"math/big"
	"strings"
	"testing"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func assertRelClose(t *testing.T, got, want *big.Float, bits int) {
	t.Helper()
	if want.Sign() == 0 {
		if got.Sign() != 0 {
			t.Errorf("expected exactly 0, got %v", got.Text('g', 20))
		}
		return
	}
	relErr := bu.PrecFloat().Sub(got, want)
	relErr.Quo(relErr, want).Abs(relErr)
	tolerance := bu.PrecFloat().SetMantExp(big.NewFloat(1), -bits)
	if relErr.Cmp(tolerance) >= 0 {
		t.Errorf("relative error %v exceeds 2^-%d (got %v, want %v)",
			relErr.Text('g', 5), bits, got.Text('g', 30), want.Text('g', 30))
	}
}

type strBigCompare[T big.Float | big.Int] struct {
	Actual         *T
	Expected       string
	ActualAsString string
}

func (container strBigCompare[T]) Equal() bool {
	return container.ActualAsString == container.Expected
}

func newCompare[T big.Float | big.Int](actual *T, expected string) *strBigCompare[T] {
	container := strBigCompare[T]{
		Actual:   actual,
		Expected: expected,
	}
	absStr := strings.Replace(container.Expected, "-", "", 1)
	decimalIndex := strings.Index(absStr, ".")
	strLen := len(absStr)
	if decimalIndex == -1 {
		strLen = 0
	} else {
		strLen -= (decimalIndex + 1)
	}
	switch v := any(container.Actual).(type) {
	case *big.Float:
		container.ActualAsString = v.Text('f', strLen)
	case *big.Int:
		container.ActualAsString = v.Text(10)
	default:
		panic("unsupported type")
	}
	return &container
}

type comparison[T any] struct {
	Own   T
	Other T
}

type binaryExpComparison struct {
	R comparison[*big.Float]
	A comparison[*big.Float]
	X comparison[*big.Int]
}

func (a binaryExp) Equal(b binaryExp) (isEqual bool, failed binaryExpComparison) {
	var binComparison binaryExpComparison
	if a.A.Cmp(b.A) != 0 {
		binComparison.A = comparison[*big.Float]{Own: a.A, Other: b.A}
	}
	if a.R.Cmp(b.R) != 0 {
		binComparison.R = comparison[*big.Float]{Own: a.R, Other: b.R}
	}
	if a.X.Cmp(b.X) != 0 {
		binComparison.X = comparison[*big.Int]{Own: a.X, Other: b.X}
	}
	return a.A.Cmp(b.A) == 0 && a.R.Cmp(b.R) == 0 && a.X.Cmp(b.X) == 0, binComparison
}
