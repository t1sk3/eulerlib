package primes

import "testing"

var sinkCircular bool

func BenchmarkIsCircular(b *testing.B) {
	for i := 0; b.Loop(); i++ {
		sinkCircular = IsCircular(100_000 + i%900_000)
	}
}
