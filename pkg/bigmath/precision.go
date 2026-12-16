package bigmath

import "math/big"

const defaultPrec = 64

func targetPrec(z *big.Float, inputs ...*big.Float) uint {
	if z.Prec() != 0 {
		return z.Prec()
	}
	var prec uint
	for _, x := range inputs {
		prec = max(prec, x.Prec())
	}
	if prec == 0 {
		return defaultPrec
	}
	return prec
}

func roundInto(z *big.Float, prec uint, result *big.Float) *big.Float {
	return z.SetPrec(prec).Set(result)
}
