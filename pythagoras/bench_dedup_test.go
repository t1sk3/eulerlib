package pythagoras

import "testing"

func BenchmarkPrimitiveTriplets(b *testing.B) {
	for b.Loop() {
		_ = PrimitiveTriplets(100_000).Count()
	}
}
