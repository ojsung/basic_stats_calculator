package bigmath

import "math/big"

// Euler sets z to e and returns it. If z's precision is 0, it uses 64 bits.
func Euler(z *big.Float) *big.Float {
	return Exp(z.SetPrec(targetPrec(z)), big.NewFloat(1))
}
