package mathx

import "testing"

var sinkFactors []uint64

func BenchmarkFactor(b *testing.B) {
	// A product of two primes near 2^31, so the time goes to Pollard's rho.
	const n = 2147483647 * 2147483629
	for b.Loop() {
		sinkFactors = Factor(n)
	}
}
