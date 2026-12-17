// Package bigmath provides Exp, Ln, FloatPow, IntPow, Euler and LnFactorial for big.Float.
//
// Every function follows the math/big convention: the result is written into z and returned, z may be the same
// variable as an input, and the result is rounded with z's precision and rounding mode. Results are within 1 ulp.
// All functions are safe for concurrent use.
package bigmath
