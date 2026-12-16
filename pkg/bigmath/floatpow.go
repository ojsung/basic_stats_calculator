package bigmath

import (
	"errors"
	"math/big"
	"math/bits"
)

// FloatPow sets z to x^y and returns it. If z's precision is 0, it takes the larger of x's and y's.
// It returns an error for x < 0 with a non-integer y, for x = 0 with y < 0, and for an infinite y.
func FloatPow(z, x, y *big.Float) (*big.Float, error) {
	prec := targetPrec(z, x, y)
	if y.IsInf() {
		return nil, errors.New("bigmath: FloatPow needs a finite exponent")
	}
	if y.IsInt() {
		n, _ := y.Int(nil)
		return IntPow(z.SetPrec(prec), x, n)
	}
	switch {
	case x.Sign() < 0:
		return nil, errors.New("bigmath: a negative base needs an integer exponent")
	case x.Sign() == 0 && y.Sign() < 0:
		return nil, errors.New("bigmath: zero raised to a negative power")
	case x.Sign() == 0:
		return z.SetPrec(prec).SetInt64(0), nil
	case x.IsInf() && y.Sign() > 0:
		return z.SetPrec(prec).SetInf(false), nil
	case x.IsInf():
		return z.SetPrec(prec).SetInt64(0), nil
	}

	// e^(y·ln x) turns an absolute error in y·ln x into a relative error in the result, so each bit of its magnitude needs a guard bit.
	xExp := x.MantExp(nil)
	magnitude := y.MantExp(nil) + bits.Len(uint(max(xExp, -xExp))) + 1
	work := prec + uint(bits.Len(prec)) + 16 + uint(min(max(0, magnitude), expSaturationExp))
	exponent, _ := Ln(new(big.Float).SetPrec(work), x)
	exponent.Mul(exponent, y)
	return Exp(z.SetPrec(prec), exponent), nil
}
