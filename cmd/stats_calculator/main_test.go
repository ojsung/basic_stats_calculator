package main

import (
	"strings"
	"testing"
)

func Test_run(t *testing.T) {
	var out strings.Builder
	if err := run(&out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// C(20,5)·0.2^5·0.8^15 = 0.1745595215568804370725
	want := "With a chance of 20 the chance of 5 successes in 20 trials is 0.17455952155688"
	if !strings.HasPrefix(out.String(), want) || !strings.HasSuffix(out.String(), "\n") {
		t.Errorf("got %q, want a line starting with %q", out.String(), want)
	}
}
