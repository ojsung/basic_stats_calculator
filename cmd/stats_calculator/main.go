package main

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"

	"github.com/ojsung/basic_stats_calculator/pkg/calculator"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out io.Writer) error {
	chanceOfSuccess, ok := new(big.Float).SetString("0.20")
	if !ok {
		return errors.New("could not parse the chance of success")
	}
	formattedChance := new(big.Float).Mul(chanceOfSuccess, big.NewFloat(100.0))
	var trials int64 = 20
	var successes int64 = 5
	probability, err := calculator.CalculateBinomialProbability(chanceOfSuccess, trials, successes)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "With a chance of", formattedChance, "the chance of", successes, "successes in", trials, "trials is", &probability)
	return err
}
