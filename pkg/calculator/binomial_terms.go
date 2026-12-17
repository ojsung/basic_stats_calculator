package calculator

import (
	"fmt"
	"math/big"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

// About half a second on a desktop, which leaves room for slower machines and concurrent requests.
const maxTerms = 1_000_000

func binomialTerms(p *big.Float, n, from, to int64) ([]big.Float, error) {
	if count := to - from + 1; count > maxTerms {
		return nil, fmt.Errorf("this needs %d binomial terms, and the limit is %d", count, maxTerms)
	}
	first, err := CalculateBinomialProbability(p, n, from)
	if err != nil {
		return nil, err
	}
	terms := make([]big.Float, 0, to-from+1)
	terms = append(terms, first)

	q := bu.PrecFloat().Sub(bu.StrToFloat("1"), p)
	// p = 1 makes p/q infinite, and Inf·0 panics, so the point mass at n is written out directly.
	if q.Sign() == 0 {
		for i := from + 1; i <= to; i++ {
			term := bu.PrecFloat()
			if i == n {
				term.SetInt64(1)
			}
			terms = append(terms, *term)
		}
		return terms, nil
	}

	ratio := bu.PrecFloat().Quo(p, q)
	prev := &terms[0]
	for i := from; i < to; i++ {
		next := bu.PrecFloat().Mul(prev, ratio)
		next.Mul(next, bu.PrecFloat().SetInt64(n-i))
		next.Quo(next, bu.PrecFloat().SetInt64(i+1))
		terms = append(terms, *next)
		prev = &terms[len(terms)-1]
	}
	return terms, nil
}

func sumTerms(terms []big.Float) *big.Float {
	sum := bu.PrecFloat()
	for i := range terms {
		// A term under half an ulp of the sum rounds away anyway, and big.Float.Add would first shift by the whole
		// exponent gap, which for far tails is millions of bits per term.
		if sum.Sign() != 0 && terms[i].MantExp(nil) < sum.MantExp(nil)-int(sum.Prec()) {
			continue
		}
		sum.Add(sum, &terms[i])
	}
	return sum
}
