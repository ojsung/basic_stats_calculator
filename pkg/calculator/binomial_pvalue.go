package calculator

import (
	"fmt"
	"math/big"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func BinomialPValue(p *big.Float, n, k int64, tail string) (pValue big.Float, err error) {
	if tail != "left" && tail != "right" && tail != "two" {
		return big.Float{}, fmt.Errorf("tail must be \"left\", \"right\", or \"two\", got %q", tail)
	}
	if err := validateBinomialInputs(p, n, k); err != nil {
		return big.Float{}, err
	}
	if tail == "right" {
		return rightTail(p, n, k)
	}
	left, _, err := CumulativeBinomialProbability(p, n, k)
	if err != nil || tail == "left" {
		return left, err
	}
	right, err := rightTail(p, n, k)
	if err != nil {
		return big.Float{}, err
	}
	minVal := &left
	if right.Cmp(&left) < 0 {
		minVal = &right
	}
	two := bu.PrecFloat().Mul(bu.StrToFloat("2"), minVal)
	if two.Cmp(bu.StrToFloat("1")) > 0 {
		return *bu.StrToFloat("1"), nil
	}
	return *two, nil
}

// rightTail returns P(X ≥ k), summed directly: 1 − CDF(k−1) cancels catastrophically when the right tail is tiny.
func rightTail(p *big.Float, n, k int64) (big.Float, error) {
	if k == 0 {
		return *bu.StrToFloat("1"), nil
	}
	terms, err := binomialTerms(p, n, k, n)
	if err != nil {
		return big.Float{}, err
	}
	return *sumTerms(terms), nil
}
