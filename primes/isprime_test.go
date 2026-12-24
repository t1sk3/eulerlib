package primes

import (
	"math/big"
	"math/rand/v2"
	"testing"
)

// TestIsPrimeAgainstSieve checks every n up to 10^7. Below 2^32, IsPrime
// uses its own Miller–Rabin path (bases 2, 7 and 61), so this covers its
// small and medium inputs exhaustively.
func TestIsPrimeAgainstSieve(t *testing.T) {
	const limit = 10_000_000
	sv := NewSieve(uint64(limit))
	for n := range uint64(limit + 1) {
		if IsPrime(n) != sv.Has(n) {
			t.Fatalf("IsPrime(%d) = %v, sieve says %v", n, IsPrime(n), sv.Has(n))
		}
	}
}

func TestIsPrimeAgainstBigAround32Bits(t *testing.T) {
	check := func(n uint64) {
		t.Helper()
		if got, want := IsPrime(n), new(big.Int).SetUint64(n).ProbablyPrime(20); got != want {
			t.Fatalf("IsPrime(%d) = %v, want %v", n, got, want)
		}
	}
	// Both sides of 2^32, where IsPrime switches arithmetic.
	for n := uint64(1<<32 - 100_000); n < 1<<32+100_000; n++ {
		check(n)
	}
	r := rand.New(rand.NewPCG(13, 14))
	for range 200_000 {
		check(r.Uint64N(1 << 32))
		check(r.Uint64() >> r.UintN(64))
	}
	for _, n := range []uint64{
		// Strong pseudoprimes to base 2.
		2047, 3277, 4033, 4681, 8321, 15841, 29341, 42799, 49141, 52633, 65281, 74665, 80581, 85489, 88357, 90751,
		// The smallest strong pseudoprimes to bases {2, 3}, {2, 3, 5} and
		// {2, 3, 5, 7}. The last is below 2^32 and passes bases 2 and 7, so
		// only base 61 rejects it.
		1373653, 25326001, 3215031751,
		// The smallest strong pseudoprime to bases 2, 7 and 61: just above
		// 2^32, where the 32-bit path is no longer used.
		4759123141,
		// The smallest strong pseudoprimes to the first 5, 6, 7 and 9 primes.
		2152302898747, 3474749660383, 341550071728321, 3825123056546413051,
		// Carmichael numbers.
		561, 1105, 1729, 2465, 2821, 6601, 41041, 825265, 321197185, 5394826801, 232250619601, 9746347772161,
		// Primes and composites at the edges.
		4294967291, 4294967311, 1<<32 - 1, 1<<32 + 1, 1<<64 - 59, 1<<64 - 1, 1<<63 - 25, 1<<63 + 1,
		// Products of primes near 2^16 and 2^32.
		65521 * 65521, 65537 * 65537, 4294967291 * 3, 4294967279 * 4294967291,
	} {
		check(n)
	}
}
