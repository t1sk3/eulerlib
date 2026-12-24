package mathx

import (
	"math/big"
	"slices"
	"testing"
)

// fuzzSeeds are inputs that have been hard for primality tests and
// factorisers: strong pseudoprimes, Carmichael numbers, prime squares,
// semiprimes of two large primes, and the edges of the 32- and 64-bit
// ranges.
var fuzzSeeds = []uint64{
	0, 1, 2, 3, 4, 1681, 2047, 3215031751, 4759123141, 3825123056546413051,
	561, 9746347772161, 65521 * 65521, 4294967291 * 4294967279,
	1<<32 - 1, 1 << 32, 1<<32 + 1, 1<<63 - 25, 1<<64 - 59, 1<<64 - 1,
}

// FuzzIsPrime compares IsPrime with math/big, whose ProbablyPrime is exact
// for every uint64.
func FuzzIsPrime(f *testing.F) {
	for _, n := range fuzzSeeds {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n uint64) {
		if got, want := IsPrime(n), new(big.Int).SetUint64(n).ProbablyPrime(0); got != want {
			t.Fatalf("IsPrime(%d) = %v, want %v", n, got, want)
		}
	})
}

// FuzzFactor checks that the factors of n are prime (by math/big), in
// ascending order, and multiply back to n.
func FuzzFactor(f *testing.F) {
	for _, n := range fuzzSeeds {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n uint64) {
		fs := Factor(n)
		if n < 2 {
			if fs != nil {
				t.Fatalf("Factor(%d) = %v, want nil", n, fs)
			}
			return
		}
		if !slices.IsSorted(fs) {
			t.Fatalf("Factor(%d) = %v is not sorted", n, fs)
		}
		prod := big.NewInt(1)
		for _, p := range fs {
			bp := new(big.Int).SetUint64(p)
			if !bp.ProbablyPrime(0) {
				t.Fatalf("Factor(%d) = %v contains the composite %d", n, fs, p)
			}
			prod.Mul(prod, bp)
		}
		if !prod.IsUint64() || prod.Uint64() != n {
			t.Fatalf("Factor(%d) = %v multiplies to %s", n, fs, prod)
		}
	})
}
