package bigmath

import (
	"math/big"
	"math/bits"
)

// e^x overflows big.Float's exponent range (about ±2^31) once |x| ≥ 2^32, so there's no point halving that many times.
const expSaturationExp = 33

// Exp sets z to e^x and returns it. If z's precision is 0, it takes x's.
// Results too large or too small for a big.Float become +Inf or 0.
//
// We want e^x, and the Taylor series for it is e^x = 1 + x + x^2/2! + x^3/3! + ...
// That series converges for every x, but for a big x it takes a ton of terms before the x^n/n! terms start shrinking.
// So we use the fact that e^x = (e^(x/2))^2. If we halve x k times, we get e^x = (e^(x/2^k))^(2^k)
// Once x/2^k is tiny, each term in the series is way smaller than the last one, so only a handful of terms gets us to full precision.
// Then we just square the result k times to get back up to e^x.
// Each squaring roughly doubles whatever rounding error we already had, so we do all of this with k extra bits (plus a few for good measure), then round at the end.
func Exp(z, x *big.Float) *big.Float {
	prec := targetPrec(z, x)
	if x.Sign() == 0 {
		return z.SetPrec(prec).SetInt64(1)
	}
	if x.IsInf() || x.MantExp(nil) >= expSaturationExp {
		if x.Sign() > 0 {
			return z.SetPrec(prec).SetInf(false)
		}
		return z.SetPrec(prec).SetInt64(0)
	}

	k := uint(max(0, x.MantExp(nil)+8))
	work := prec + k + uint(bits.Len(prec)) + 16
	r := new(big.Float).SetPrec(work).SetMantExp(x, -int(k))

	sum := new(big.Float).SetPrec(work).SetInt64(1)
	term := new(big.Float).SetPrec(work).SetInt64(1)
	n := new(big.Float).SetPrec(work)
	for i := int64(1); term.Sign() != 0 && term.MantExp(nil) > -int(work); i++ {
		term.Mul(term, r)
		term.Quo(term, n.SetInt64(i))
		sum.Add(sum, term)
	}

	for range k {
		sum.Mul(sum, sum)
	}
	return roundInto(z, prec, sum)
}
