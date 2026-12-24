package mathx

import (
	"math"
	"math/big"
	"testing"
)

func TestGcd(t *testing.T) {
	for a := -128; a <= 127; a++ {
		for b := -128; b <= 127; b++ {
			g := Gcd(int8(a), int8(b))
			want := new(big.Int).GCD(nil, nil, big.NewInt(int64(abs(a))), big.NewInt(int64(abs(b)))).Int64()
			if want == 128 {
				if g != math.MinInt8 {
					t.Fatalf("Gcd(%d, %d) = %d, want MinInt8", a, b, g)
				}
				continue
			}
			// No absolute value is taken: the sign is whatever Euclid leaves.
			if int64(abs(int(g))) != want {
				t.Fatalf("Gcd(%d, %d) = %d, want ±%d", a, b, g, want)
			}
		}
	}
	if g := Gcd[uint64](math.MaxUint64, 1<<63); g != 1 {
		t.Errorf("Gcd(MaxUint64, 2^63) = %d", g)
	}
	if g := Gcd[uint64](0, 0); g != 0 {
		t.Errorf("Gcd(0, 0) = %d", g)
	}
}

func TestReduce(t *testing.T) {
	for x := -128; x <= 127; x++ {
		for m := 1; m <= 127; m++ {
			if got, want := Reduce(int8(x), int8(m)), uint64(((x%m)+m)%m); got != want {
				t.Fatalf("Reduce(%d, %d) = %d, want %d", x, m, got, want)
			}
		}
	}
	if got := Reduce[uint64](math.MaxUint64, 10); got != 5 {
		t.Errorf("Reduce(MaxUint64, 10) = %d", got)
	}
	if got := Reduce[int64](math.MinInt64, math.MaxInt64); got != math.MaxInt64-1 {
		t.Errorf("Reduce(MinInt64, MaxInt64) = %d", got)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
