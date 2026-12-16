package bigutils

import (
	"math/big"
)

func StrToFloat(value string) *big.Float {
	f, _ := PrecFloat().SetString(value)
	return f
}

func PrecFloat(precision ...uint) *big.Float {
	prec := uint(256)
	if len(precision) != 0 {
		prec = precision[0]
	}
	return new(big.Float).SetPrec(prec).SetMode(big.ToNearestEven)
}
