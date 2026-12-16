package bigmath

import (
	"errors"
	"math/big"
)

// IntPow sets z to x^n and returns it. If z's precision is 0, it takes x's. n may be negative.
// It returns an error for x = 0 with n < 0.
func IntPow(z, x *big.Float, n *big.Int) (*big.Float, error) {
	if x.Sign() == 0 && n.Sign() < 0 {
		return nil, errors.New("bigmath: zero raised to a negative power")
	}
	prec := targetPrec(z, x)
	if new(big.Float).Abs(x).Cmp(big.NewFloat(1)) == 0 {
		if x.Sign() < 0 && n.Bit(0) == 1 {
			return z.SetPrec(prec).SetInt64(-1), nil
		}
		return z.SetPrec(prec).SetInt64(1), nil
	}
	exponent := new(big.Int).Abs(n)
	// Each squaring costs a guard bit, but an x with p bits that isn't ±1 is at least 2^-p away from it, so it overflows or underflows within p + 33 squarings.
	work := prec + min(uint(exponent.BitLen()), x.Prec()+expSaturationExp) + 8
	base := new(big.Float).SetPrec(work).Set(x)
	result := new(big.Float).SetPrec(work).SetInt64(1)
	for i := range exponent.BitLen() {
		if exponent.Bit(i) == 1 {
			result.Mul(result, base)
		}
		if i == exponent.BitLen()-1 {
			break
		}
		base.Mul(base, base)
		// The top bit is always set, so once base has overflowed or underflowed the final result will too; the remaining squarings can't change it.
		if base.IsInf() || base.Sign() == 0 {
			result.Mul(result, base)
			break
		}
	}
	if n.Sign() < 0 {
		result.Quo(new(big.Float).SetPrec(work).SetInt64(1), result)
	}
	return roundInto(z, prec, result), nil
}
