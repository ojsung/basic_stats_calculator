package bigmath

import (
	"math/big"
	"sync"
	"testing"
)

func Test_Concurrent(t *testing.T) {
	run := func(i int) [4]*big.Float {
		prec := uint(64 + 32*i)
		x := big.NewFloat(0.1 + float64(i))
		lnX, _ := Ln(withPrec(prec), x)
		pow, _ := FloatPow(withPrec(prec), x, big.NewFloat(1.25))
		return [4]*big.Float{Exp(withPrec(prec), x), lnX, pow, Euler(withPrec(prec))}
	}

	const goroutines = 32
	var want [goroutines][4]*big.Float
	for i := range goroutines {
		want[i] = run(i)
	}

	var got [goroutines][4]*big.Float
	var wg sync.WaitGroup
	for i := range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = run(i)
		}()
	}
	wg.Wait()

	for i := range goroutines {
		for j := range want[i] {
			if got[i][j].Cmp(want[i][j]) != 0 {
				t.Errorf("goroutine %d result %d: got %v, want %v", i, j, got[i][j], want[i][j])
			}
		}
	}
}
