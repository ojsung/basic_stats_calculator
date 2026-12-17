package bigutils

import (
	"math"
	"math/big"
)

func ToStr[T big.Int | big.Float](value *T, places ...int) string {
	decimals := 16
	if len(places) > 0 {
		decimals = places[0]
	}
	switch v := any(value).(type) {
	case *big.Float:
		// Text expands the whole decimal before rounding, which for a far-tail probability like 2^-(2^30) never finishes.
		// Anything under 2^-(ceil(decimals·log2(10))+1) is below half the last place, so it rounds to zero anyway.
		if v.Sign() != 0 && v.MantExp(nil) <= -int(math.Ceil(float64(decimals)*math.Log2(10)))-1 {
			zero := new(big.Float)
			if v.Sign() < 0 {
				zero.Neg(zero)
			}
			return zero.Text('f', decimals)
		}
		return v.Text('f', decimals)
	case *big.Int:
		return v.Text(10)
	default:
		panic("unsupported type")
	}
}

func RoundUp(float *big.Float) *big.Int {
	intVal, _ := float.Int(new(big.Int))
	if float.IsInt() || float.Sign() == -1 {
		return intVal
	}

	return intVal.Add(intVal, big.NewInt(1))
}

func RoundDown(float *big.Float) *big.Int {
	intVal, _ := float.Int(new(big.Int))
	if float.IsInt() || float.Sign() == 1 {
		return intVal
	}
	return intVal.Sub(intVal, big.NewInt(1))
}
