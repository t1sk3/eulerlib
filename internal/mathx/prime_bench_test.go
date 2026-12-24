package mathx

import (
	"math/rand/v2"
	"testing"
)

var sinkPrime bool

// benchInputs returns 1024 odd values in [lo, hi).
func benchInputs(lo, hi uint64) []uint64 {
	r := rand.New(rand.NewPCG(11, 12))
	in := make([]uint64, 1024)
	for i := range in {
		in[i] = (lo + r.Uint64N(hi-lo)) | 1
	}
	return in
}

func BenchmarkIsPrime(b *testing.B) {
	for _, c := range []struct {
		name   string
		lo, hi uint64
	}{
		{"small", 0, 10_000},
		{"32bit", 1 << 31, 1 << 32},
		{"64bit", 1 << 62, 1<<64 - 1},
	} {
		in := benchInputs(c.lo, c.hi)
		b.Run(c.name, func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				sinkPrime = IsPrime(in[i&1023])
			}
		})
	}
	// The review's workload: every n below 5,000,000.
	b.Run("sweep5e6", func(b *testing.B) {
		for b.Loop() {
			for n := range uint64(5_000_000) {
				sinkPrime = IsPrime(n)
			}
		}
	})
}
