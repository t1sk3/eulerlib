package numtheory

import "testing"

var sinkInt64 int64

func BenchmarkGcd(b *testing.B) {
	for i := int64(0); b.Loop(); i++ {
		sinkInt64 = Gcd(1_000_000_007*(i&1023+1), 998_244_353*(i&511+1))
	}
}

func BenchmarkMulModNegative(b *testing.B) {
	for i := int64(0); b.Loop(); i++ {
		sinkInt64 = MulMod(-i-123456789, i+987654321, 1_000_000_007)
	}
}

func BenchmarkMultiplicativeOrder(b *testing.B) {
	for i := int64(0); b.Loop(); i++ {
		sinkInt64 = MultiplicativeOrder(10, 1_000_003+2*(i&63)).OrElse(0)
	}
}
