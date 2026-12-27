package eulerlib_test

// These benchmarks compare functions that answer the same question in
// different ways, for docs/performance.md and the "Choosing the right
// function" section of the readme. Reproduce with:
//
//	go test -run '^$' -bench . -count 10 . | tee bench.txt

import (
	"math/rand/v2"
	"testing"

	"github.com/t1sk3/eulerlib/v5/numtheory"
	"github.com/t1sk3/eulerlib/v5/primes"
	"github.com/t1sk3/go-utils/stream"
)

var (
	sinkInt   int
	sinkInt64 int64
)

// Counting the primes up to 10^7: one IsPrime per number, a Sieve, the
// segmented-sieve stream behind Count, and Pi, which counts without
// enumerating.
func BenchmarkCountPrimesTo1e7(b *testing.B) {
	const n = 10_000_000
	b.Run("IsPrime", func(b *testing.B) {
		for b.Loop() {
			c := 0
			for i := range n + 1 {
				if primes.IsPrime(i) {
					c++
				}
			}
			sinkInt = c
		}
	})
	b.Run("NewSieve", func(b *testing.B) {
		for b.Loop() {
			sinkInt = primes.NewSieve(n).Count()
		}
	})
	b.Run("Count", func(b *testing.B) {
		for b.Loop() {
			sinkInt = primes.Count(0, n)
		}
	})
	b.Run("Pi", func(b *testing.B) {
		for b.Loop() {
			sinkInt = primes.Pi(n)
		}
	})
}

// Summing the primes up to 10^7: the stream behind Sum, and SumUpTo.
func BenchmarkSumPrimesTo1e7(b *testing.B) {
	const n = 10_000_000
	b.Run("Sum", func(b *testing.B) {
		for b.Loop() {
			sinkInt64 = primes.Sum[int64](0, n)
		}
	})
	b.Run("SumUpTo", func(b *testing.B) {
		for b.Loop() {
			sinkInt64 = primes.SumUpTo(n).Int64()
		}
	})
}

// The primes in a window of 10^6 far from 0: one IsPrime per odd number,
// and Between, which sieves the window.
func BenchmarkPrimesInWindowAt1e12(b *testing.B) {
	const lo, width = 1_000_000_000_000, 1_000_000
	b.Run("IsPrime", func(b *testing.B) {
		for b.Loop() {
			c := 0
			for i := int64(lo + 1); i < lo+width; i += 2 {
				if primes.IsPrime(i) {
					c++
				}
			}
			sinkInt = c
		}
	})
	b.Run("Between", func(b *testing.B) {
		for b.Loop() {
			sinkInt = stream.FromSeq(primes.Between[int64](lo, lo+width)).Count()
		}
	})
}

// One primality test on a scattered value, where no sieve applies.
func BenchmarkIsPrimeScattered(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	in := make([]uint64, 1024)
	for i := range in {
		in[i] = r.Uint64() | 1
	}
	for i := 0; b.Loop(); i++ {
		sinkInt += btoi(primes.IsPrime(in[i&1023]))
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// φ(n) for every n up to 10^6: Totient per number, or TotientSieve.
func BenchmarkTotientsTo1e6(b *testing.B) {
	const n = 1_000_000
	b.Run("Totient", func(b *testing.B) {
		for b.Loop() {
			var s int64
			for i := range int64(n + 1) {
				s += numtheory.Totient(i)
			}
			sinkInt64 = s
		}
	})
	b.Run("TotientSieve", func(b *testing.B) {
		for b.Loop() {
			var s int64
			for _, t := range numtheory.TotientSieve[int64](n) {
				s += t
			}
			sinkInt64 = s
		}
	})
}

// Factorizing every n up to 10^6: Factors per number, or FactorsSPF with a
// smallest-prime-factor table (the time includes building the table).
func BenchmarkFactorizeTo1e6(b *testing.B) {
	const n = 1_000_000
	b.Run("Factors", func(b *testing.B) {
		for b.Loop() {
			c := 0
			for i := range n + 1 {
				for range numtheory.Factors(i) {
					c++
				}
			}
			sinkInt = c
		}
	})
	b.Run("FactorsSPF", func(b *testing.B) {
		for b.Loop() {
			spf := primes.SmallestFactorSieve(n)
			c := 0
			for i := range n + 1 {
				for range numtheory.FactorsSPF(i, spf) {
					c++
				}
			}
			sinkInt = c
		}
	})
}
