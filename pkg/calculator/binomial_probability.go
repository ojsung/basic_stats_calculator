package calculator

import (
	"errors"
	"math/big"
	"math/bits"

	"github.com/ojsung/basic_stats_calculator/pkg/bigmath"
	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func CalculateBinomialProbability(chanceOfSuccess *big.Float, trials int64, successes int64) (probability big.Float, err error) {
	if err := validateBinomialInputs(chanceOfSuccess, trials, successes); err != nil {
		return big.Float{}, err
	}
	result := bu.PrecFloat()
	switch {
	case chanceOfSuccess.Sign() == 0:
		if successes == 0 {
			result.SetInt64(1)
		}
		return *result, nil
	case chanceOfSuccess.Cmp(bu.StrToFloat("1")) == 0:
		if successes == trials {
			result.SetInt64(1)
		}
		return *result, nil
	}
	return *bigmath.Exp(result, lnBinomialProbability(chanceOfSuccess, trials, successes, result.Prec())), nil
}

func validateBinomialInputs(chanceOfSuccess *big.Float, trials, successes int64) error {
	if chanceOfSuccess == nil {
		return errors.New("binomial probability chance of success (p) is missing")
	}
	if chanceOfSuccess.Sign() < 0 || chanceOfSuccess.Cmp(bu.StrToFloat("1")) > 0 {
		return errors.New("binomial probability chance of success (p) must be between 0 and 1")
	}
	if successes < 0 {
		return errors.New("binomial probability successes (k) cannot be negative")
	}
	if trials < successes {
		return errors.New("binomial probability trials (n) cannot be less than successes (k)")
	}
	return nil
}

// lnBinomialProbability returns ln C(n,k) + k·ln(p) + (n-k)·ln(q) for 0 < p < 1.
// Building C(n,k) exactly takes about n bits, which is what made large n take minutes; its log takes the same time for any n.
func lnBinomialProbability(p *big.Float, n, k int64, prec uint) *big.Float {
	// 1 - p is exact at p's precision when p ≥ 1/2, which is the only time q is small enough for its exponent to matter.
	pExp := p.MantExp(nil)
	qExp := new(big.Float).SetPrec(p.Prec()).Sub(big.NewFloat(1), p).MantExp(nil)

	// The pieces are as large as n·ln(n), n·|ln p| or n·|ln q|, and Exp turns their absolute error into the result's
	// relative error, so each bit of that magnitude needs a guard bit.
	magnitude := bits.Len64(uint64(n)) + max(6, bits.Len(uint(-pExp)+1), bits.Len(uint(-qExp)+1))
	work := prec + uint(magnitude) + uint(bits.Len(prec)) + 16

	newWork := func() *big.Float { return new(big.Float).SetPrec(work) }
	lnNFact, _ := bigmath.LnFactorial(newWork(), n)
	lnKFact, _ := bigmath.LnFactorial(newWork(), k)
	lnRestFact, _ := bigmath.LnFactorial(newWork(), n-k)
	sum := newWork().Sub(lnNFact, lnKFact)
	sum.Sub(sum, lnRestFact)

	lnP, _ := bigmath.Ln(newWork(), p)
	sum.Add(sum, lnP.Mul(lnP, newWork().SetInt64(k)))

	// Rounding q to work bits moves ln(q) by about 2^-work, and the guard bits already cover multiplying that by n - k.
	// Building q exactly instead would take as many bits as p's exponent, which a short input like 1e-600000000 makes billions.
	q := newWork().Sub(big.NewFloat(1), p)
	lnQ, _ := bigmath.Ln(newWork(), q)
	sum.Add(sum, lnQ.Mul(lnQ, newWork().SetInt64(n-k)))
	return sum
}
