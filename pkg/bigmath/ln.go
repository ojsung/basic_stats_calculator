package bigmath

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
)

// Newton evaluates e^(-y) ≈ 1/x, which overflows when x is within a binade of big.Float's smallest exponent.
// Far enough out, ln(x) = ln(m) + e·ln(2) has no cancellation, so we take that path instead.
const extremeExp = 1 << 30

// The float64 seed is good to about 53 bits; 50 leaves room for rounding in math.Log.
const seedBits = 50

// Ln sets z to the natural log of x and returns it. If z's precision is 0, it takes x's.
// It returns an error unless x is finite and greater than 0.
//
// There's no nice fast series for ln(x) that works everywhere. The ln(1 + x) Taylor series only converges for -1 < x <= 1, and it crawls near the edges.
// But we already have a fast e^x, and ln is just its inverse. So we're looking for the y where e^y = x, which is the root of f(y) = e^y - x.
// Newton's method finds roots by following tangent lines: y_(n+1) = y_n - f(y_n)/f'(y_n)
// Here f'(y) = e^y, so y_(n+1) = y_n - (e^(y_n) - x)/e^(y_n) => y_(n+1) = y_n + x/e^(y_n) - 1
// Newton's method converges quadratically, which means each step roughly doubles the number of correct digits.
// float64's math.Log gives us a starting guess with ~53 correct bits, so 256 bits only takes about 3 steps.
func Ln(z, x *big.Float) (*big.Float, error) {
	if x.Sign() <= 0 || x.IsInf() {
		return nil, errors.New("bigmath: Ln is only defined for finite x > 0")
	}
	prec := targetPrec(z, x)
	if x.Cmp(big.NewFloat(1)) == 0 {
		return z.SetPrec(prec).SetInt64(0), nil
	}
	work := prec + uint(bits.Len(prec)) + 16
	mant := new(big.Float)
	exp := x.MantExp(mant)
	if exp < extremeExp && exp > -extremeExp {
		return roundInto(z, prec, newtonLn(x, work)), nil
	}
	y := newtonLn(big.NewFloat(2), work)
	y.Mul(y, new(big.Float).SetInt64(int64(exp)))
	y.Add(y, newtonLn(mant, work))
	return roundInto(z, prec, y), nil
}

func newtonLn(x *big.Float, work uint) *big.Float {
	seed := lnSeed(x)
	// Near x = 1, ln(x) is tiny and each step's x·e^(-y) - 1 cancels down to it, so it needs as many extra bits as ln(x) has leading zeros.
	work += uint(max(0, -seed.MantExp(nil)))
	y := new(big.Float).SetPrec(work).Set(seed)
	one := big.NewFloat(1)
	for range bits.Len(work/seedBits) + 1 {
		step := Exp(new(big.Float).SetPrec(work), new(big.Float).Neg(y))
		step.Mul(step, x)
		y.Add(y, step.Sub(step, one))
	}
	return y
}

func lnSeed(x *big.Float) *big.Float {
	d := new(big.Float).SetPrec(max(x.Prec(), 64)).Sub(x, big.NewFloat(1))
	if d.MantExp(nil) < -seedBits {
		return d
	}
	if d.MantExp(nil) < 0 {
		f, _ := d.Float64()
		return big.NewFloat(math.Log1p(f))
	}
	mant := new(big.Float)
	exp := x.MantExp(mant)
	m, _ := mant.Float64()
	return big.NewFloat(math.Log(m) + float64(exp)*math.Ln2)
}
