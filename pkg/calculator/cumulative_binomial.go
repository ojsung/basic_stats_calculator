package calculator

import (
	"errors"
	"math/big"
)

func CumulativeBinomialProbability(p *big.Float, n, k int64) (cumulative big.Float, terms []big.Float, err error) {
	if k < 0 {
		return big.Float{}, nil, errors.New("cumulative binomial probability k cannot be negative")
	}
	if n < k {
		return big.Float{}, nil, errors.New("cumulative binomial probability n cannot be less than k")
	}
	terms, err = binomialTerms(p, n, 0, k)
	if err != nil {
		return big.Float{}, nil, err
	}
	return *sumTerms(terms), terms, nil
}
