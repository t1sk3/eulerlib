package sequences

import "testing"

var sinkInt int

func BenchmarkLinearRecurrenceMod(b *testing.B) {
	coeffs, initial := []int{1, -1, 2}, []int{-3, 1, 4}
	for i := 0; b.Loop(); i++ {
		sinkInt = LinearRecurrenceMod(coeffs, initial, uint64(1e15)+uint64(i&1023), 1_000_000_007)
	}
}
