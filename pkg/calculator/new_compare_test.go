package calculator

import (
	"math/big"
	"testing"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
)

func Test_newCompareInt(t *testing.T) {
	tests := []struct {
		name        string
		actual      *big.Int
		expected    string
		expectedStr string
		shouldEqual bool
	}{
		{"It should match equal integers", new(big.Int).SetInt64(12345), "12345", "12345", true},
		{"It should match equal negative integers", new(big.Int).SetInt64(-98765), "-98765", "-98765", true},
		{"It should detect mismatched integers", new(big.Int).SetInt64(12345), "54321", "12345", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare := newCompare[big.Int](tt.actual, tt.expected)

			if compare.ActualAsString != tt.expectedStr {
				t.Errorf("newCompare(%v, %s).ActualAsString = %s; want %s", tt.actual, tt.expected, compare.ActualAsString, tt.expectedStr)
			}

			if compare.Equal() != tt.shouldEqual {
				t.Errorf("newCompare(%v, %s).Equal() = %v; want %v", tt.actual, tt.expected, compare.Equal(), tt.shouldEqual)
			}
		})
	}
}

func Test_newCompareFloat(t *testing.T) {
	tests := []struct {
		name        string
		actual      *big.Float
		expected    string
		expectedStr string
		shouldEqual bool
	}{
		{"It should match equal floats", bu.StrToFloat("123.456"), "123.456", "123.456", true},
		{"It should match equal negative floats", bu.StrToFloat("-987.654"), "-987.654", "-987.654", true},
		{"It should detect mismatched floats", bu.StrToFloat("123.456"), "123.45", "123.456", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare := newCompare(tt.actual, tt.expected)

			if tt.shouldEqual && compare.ActualAsString != tt.expectedStr {
				t.Errorf("newCompare(%v, %s).ActualAsString = %s; want %s", tt.actual, tt.expected, compare.ActualAsString, tt.expectedStr)
			}

			if compare.Equal() != tt.shouldEqual {
				t.Errorf("newCompare(%v, %s).Equal() = %v; want %v", tt.actual, tt.expected, compare.Equal(), tt.shouldEqual)
			}
		})
	}
}

func Test_strBigCompareEqual(t *testing.T) {
	tests := []struct {
		name           string
		actualAsString string
		expected       string
		shouldEqual    bool
	}{
		{"It should match equal integers as strings", "12345", "12345", true},
		{"It should match equal negative integers as strings", "-98765", "-98765", true},
		{"It should match equal floats as strings", "123.456", "123.456", true},
		{"It should match equal negative floats as strings", "-987.654", "-987.654", true},
		{"It should detect mismatched floats as strings", "123.456", "123.45", false},
		{"It should detect mismatched integers as strings", "12345", "54321", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container := strBigCompare[big.Float]{
				ActualAsString: tt.actualAsString,
				Expected:       tt.expected,
			}

			if container.Equal() != tt.shouldEqual {
				t.Errorf("strBigCompare{ActualAsString: %s, Expected: %s}.Equal() = %v; want %v",
					tt.actualAsString, tt.expected, container.Equal(), tt.shouldEqual)
			}
		})
	}
}
