package bigmath

import (
	"math/big"
	"strconv"
	"testing"
)

func assertWithinULP(t *testing.T, got, want *big.Float, prec uint) {
	t.Helper()
	if got.Prec() != prec {
		t.Errorf("got precision %d, want %d", got.Prec(), prec)
	}
	if want.Sign() == 0 {
		if got.Sign() != 0 {
			t.Errorf("got %v, want exactly 0", got.Text('g', 40))
		}
		return
	}
	diff := new(big.Float).SetPrec(prec+64).Sub(got, want)
	diff.Abs(diff)
	ulp := new(big.Float).SetMantExp(big.NewFloat(1), want.MantExp(nil)-int(prec))
	if diff.Cmp(ulp) > 0 {
		ulps, _ := diff.Quo(diff, ulp).Float64()
		t.Errorf("off by %.3g ulps at %d bits:\n got  %v\n want %v", ulps, prec, got.Text('p', 0), want.Text('p', 0))
	}
}

func ref(s string, prec uint) *big.Float {
	f, _, err := big.ParseFloat(s, 10, prec+64, big.ToNearestEven)
	if err != nil {
		panic(err)
	}
	return f
}

func withPrec(prec uint) *big.Float {
	return new(big.Float).SetPrec(prec)
}

func eRef(prec uint) *big.Float {
	sum := withPrec(prec).SetInt64(1)
	term := withPrec(prec).SetInt64(1)
	for k := int64(1); term.MantExp(nil) > -int(prec)-8; k++ {
		term.Quo(term, withPrec(prec).SetInt64(k))
		sum.Add(sum, term)
	}
	return sum
}

func itoa(n uint) string {
	return strconv.FormatUint(uint64(n), 10)
}

func ln2Ref(prec uint) *big.Float {
	sum := withPrec(prec)
	power := withPrec(prec).SetInt64(1)
	term := withPrec(prec).SetInt64(1)
	for k := int64(1); term.MantExp(nil) > -int(prec)-8; k++ {
		power.SetMantExp(power, -1)
		term.Quo(power, withPrec(prec).SetInt64(k))
		sum.Add(sum, term)
	}
	return sum
}
