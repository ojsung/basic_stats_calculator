package bigmath

import (
	"errors"
	"math/big"
	"math/bits"
)

// LnFactorial sets z to ln(n!) and returns it. If z's precision is 0, it uses 64 bits.
// It returns an error for n < 0.
//
// Stirling's series, ln(n!) = (n + 1/2)·ln(n) - n + ln(2π)/2 + Σ B_2j / (2j·(2j-1)·n^(2j-1)), costs the same for any n.
// It's asymptotic, not convergent: its terms only shrink until j ≈ πn, so the best it can do is about 9n bits.
// That's useless for small n, but a small n! is cheap to build exactly, so below the working precision we just take Ln of it.
func LnFactorial(z *big.Float, n int64) (*big.Float, error) {
	if n < 0 {
		return nil, errors.New("bigmath: LnFactorial is only defined for n >= 0")
	}
	prec := targetPrec(z)
	if n < 2 {
		return z.SetPrec(prec).SetInt64(0), nil
	}
	work := prec + uint(bits.Len(prec)) + 16
	if uint64(n) < uint64(work) {
		exact := new(big.Float).SetPrec(work).SetInt(new(big.Int).MulRange(1, n))
		lnExact, _ := Ln(new(big.Float).SetPrec(work), exact)
		return roundInto(z, prec, lnExact), nil
	}
	return roundInto(z, prec, stirling(n, work)), nil
}

func stirling(n int64, work uint) *big.Float {
	nf := new(big.Float).SetPrec(work).SetInt64(n)
	lnN, _ := Ln(new(big.Float).SetPrec(work), nf)
	y := new(big.Float).SetPrec(work).SetFloat64(0.5)
	y.Add(y, nf).Mul(y, lnN).Sub(y, nf)

	twoPi := pi(work)
	lnTwoPi, _ := Ln(new(big.Float).SetPrec(work), twoPi.SetMantExp(twoPi, 1))
	y.Add(y, lnTwoPi.SetMantExp(lnTwoPi, -1))

	nSquared := new(big.Float).SetPrec(work).Mul(nf, nf)
	power := new(big.Float).SetPrec(work).Set(nf)
	bernoulli := []*big.Rat{big.NewRat(1, 1), big.NewRat(-1, 2)}
	for j := int64(1); ; j++ {
		for int64(len(bernoulli)) <= 2*j {
			bernoulli = append(bernoulli, nextBernoulli(bernoulli))
		}
		term := new(big.Float).SetPrec(work).SetRat(bernoulli[2*j])
		term.Quo(term, power)
		term.Quo(term, new(big.Float).SetInt64(2*j*(2*j-1)))
		// The series alternates, so the error after stopping is smaller than the first term we leave out.
		if term.MantExp(nil) < y.MantExp(nil)-int(work) {
			return y
		}
		y.Add(y, term)
		power.Mul(power, nSquared)
	}
}

// nextBernoulli returns B_m for m = len(known), from Σ_{k=0}^{m} C(m+1, k)·B_k = 0.
func nextBernoulli(known []*big.Rat) *big.Rat {
	m := int64(len(known))
	if m%2 == 1 {
		return new(big.Rat)
	}
	sum := new(big.Rat)
	for k, b := range known {
		coefficient := new(big.Rat).SetInt(new(big.Int).Binomial(m+1, int64(k)))
		sum.Add(sum, coefficient.Mul(coefficient, b))
	}
	return sum.Quo(sum, big.NewRat(-(m+1), 1))
}

// pi uses Machin's formula, π = 16·arctan(1/5) - 4·arctan(1/239), because both series converge quickly.
func pi(prec uint) *big.Float {
	work := prec + 16
	result := arctanInverse(5, work)
	result.Mul(result, big.NewFloat(16))
	correction := arctanInverse(239, work)
	correction.Mul(correction, big.NewFloat(4))
	return result.Sub(result, correction)
}

// arctanInverse returns arctan(1/x) = Σ (-1)^k / ((2k+1)·x^(2k+1)).
func arctanInverse(x int64, prec uint) *big.Float {
	power := new(big.Float).SetPrec(prec).SetInt64(1)
	power.Quo(power, new(big.Float).SetInt64(x))
	sum := new(big.Float).SetPrec(prec).Set(power)
	xSquared := new(big.Float).SetInt64(x * x)
	for k := int64(1); ; k++ {
		power.Quo(power, xSquared)
		term := new(big.Float).SetPrec(prec).Quo(power, new(big.Float).SetInt64(2*k+1))
		if term.MantExp(nil) < -int(prec) {
			return sum
		}
		if k%2 == 1 {
			sum.Sub(sum, term)
		} else {
			sum.Add(sum, term)
		}
	}
}
