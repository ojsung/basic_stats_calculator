package calculator

import (
	"errors"
	"math/big"
	"math/bits"

	"github.com/ojsung/basic_stats_calculator/pkg/bigmath"
	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func CalculateBinomialProbability(chanceOfSuccess *big.Float, trials int64, successes int64) (probability big.Float, err error) {
	if successes < 0 {
		return big.Float{}, errors.New("binomial probability successes (k) cannot be negative")
	}
	if trials < successes {
		return big.Float{}, errors.New("binomial probability trials (n) cannot be less than successes (k)")
	}
	if chanceOfSuccess.Cmp(bu.StrToFloat("0")) < 0 || chanceOfSuccess.Cmp(bu.StrToFloat("1")) > 0 {
		return big.Float{}, errors.New("binomial probability chance of success (p) must be between 0 and 1")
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

// lnBinomialProbability returns ln C(n,k) + k·ln(p) + (n-k)·ln(q) for 0 < p < 1.
// Building C(n,k) exactly takes about n bits, which is what made large n take minutes; its log takes the same time for any n.
func lnBinomialProbability(p *big.Float, n, k int64, prec uint) *big.Float {
	// With p's bits starting at 2^pExp, 1 - p fits exactly in this many bits, so ln(q) ≈ -p keeps its precision even for a tiny p.
	pExp := p.MantExp(nil)
	q := new(big.Float).SetPrec(p.Prec()+uint(-pExp)+1).Sub(big.NewFloat(1), p)
	qExp := q.MantExp(nil)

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

	lnQ, _ := bigmath.Ln(newWork(), q)
	sum.Add(sum, lnQ.Mul(lnQ, newWork().SetInt64(n-k)))
	return sum
}
