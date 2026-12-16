package bigutils

import (
	"math/big"
)

func ToStr[T big.Int | big.Float](value *T, places ...int) string {
	decimals := 16
	if len(places) > 0 {
		decimals = places[0]
	}
	switch v := any(value).(type) {
	case *big.Float:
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
