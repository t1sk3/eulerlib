package primes

import (
	"math/big"
	"math/rand/v2"
	"strconv"
	"testing"
)

// circularRef rotates the decimal digits of n as strings and tests each
// rotation with math/big, so no rotation can overflow.
func circularRef(n uint64) bool {
	if n < 2 {
		return false
	}
	s := strconv.FormatUint(n, 10)
	for i := range s {
		r, _ := new(big.Int).SetString(s[i:]+s[:i], 10)
		if !r.ProbablyPrime(20) {
			return false
		}
	}
	return true
}

func TestIsCircular20Digits(t *testing.T) {
	// Twenty-digit uint64 values, whose rotations can exceed 2^64. The
	// candidates use only the digits 1, 3, 7 and 9 (any other digit ends
	// some rotation and makes it composite) and start with 1 so they fit.
	r := rand.New(rand.NewPCG(5, 6))
	digits := "1379"
	deep := 0
	for range 20_000 {
		b := []byte{'1'}
		for range 19 {
			b = append(b, digits[r.IntN(4)])
		}
		n, err := strconv.ParseUint(string(b), 10, 64)
		if err != nil {
			continue // above MaxUint64
		}
		if got, want := IsCircular(n), circularRef(n); got != want {
			t.Fatalf("IsCircular(%d) = %v, want %v", n, got, want)
		}
		if IsPrime(n) {
			deep++
		}
	}
	if deep == 0 {
		t.Fatal("no prime candidate was tested beyond the first rotation")
	}
	for _, n := range []uint64{1111111111111111111, 11111111111111111113, 13131313131313131313, 1<<64 - 59} {
		if got, want := IsCircular(n), circularRef(n); got != want {
			t.Errorf("IsCircular(%d) = %v, want %v", n, got, want)
		}
	}
}
