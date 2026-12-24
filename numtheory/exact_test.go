package numtheory

import (
	"testing"

	"github.com/t1sk3/eulerlib/v4/internal/mathx"
	"github.com/t1sk3/go-utils/types/constraints"
)

// aliquotRef is the sum of the proper divisors of n >= 1, by trial
// division in uint64 (exact for the small n these tests use).
func aliquotRef(n uint64) uint64 {
	if n < 2 {
		return 0
	}
	s := uint64(1)
	for d := uint64(2); d*d <= n; d++ {
		if n%d == 0 {
			s += d
			if d*d != n {
				s += n / d
			}
		}
	}
	return s
}

func amicableRef(n uint64) bool {
	m := aliquotRef(n)
	return m != n && aliquotRef(m) == n
}

func amicableExhaustive[E constraints.Integer](t *testing.T) {
	for v := int64(mathx.MinOf[E]()); v <= int64(mathx.MaxOf[E]()); v++ {
		want := v > 0 && amicableRef(uint64(v))
		if got := IsAmicable(E(v)); got != want {
			t.Fatalf("IsAmicable[%T](%d) = %v, want %v", E(0), v, got, want)
		}
	}
}

func TestIsAmicableExact(t *testing.T) {
	// 220's partner, 284, does not fit in a uint8 or an int8; it used to
	// wrap to 28.
	amicableExhaustive[uint8](t)
	amicableExhaustive[int8](t)
	amicableExhaustive[int16](t)
	amicableExhaustive[uint16](t)

	// Pairs near the top of the 64-bit range, where the partner's divisor
	// sum does not fit in an int64.
	for _, n := range []uint64{1 << 62, 1<<63 - 1, 1 << 63, 1<<64 - 1, 9_200_000_000_000_000_000} {
		if IsAmicable(n) || IsAmicable(int64(n>>1)) {
			t.Errorf("IsAmicable near 2^63/2^64 for %d", n)
		}
	}
	for _, p := range [][2]uint64{{1184, 1210}, {2620, 2924}, {5020, 5564}, {6232, 6368}, {10744, 10856}, {12285, 14595}, {17296, 18416}, {63020, 76084}, {1_175_265, 1_438_983}, {111_448_537_712, 118_853_793_424}} {
		if !IsAmicable(p[0]) || !IsAmicable(p[1]) || !IsAmicable(int64(p[0])) || !IsAmicable(int64(p[1])) {
			t.Errorf("IsAmicable(%d / %d) = false", p[0], p[1])
		}
	}
}

func TestExtGcdInt8(t *testing.T) {
	for a := -128; a <= 127; a++ {
		for b := -128; b <= 127; b++ {
			g, x, y := ExtGcd(int8(a), int8(b))
			want := gcdRef(a, b)
			if want == 128 {
				// 2^7 does not fit: documented to come back as -128,
				// like Gcd.
				if g != -128 {
					t.Fatalf("ExtGcd(%d, %d) g = %d, want -128", a, b, g)
				}
				continue
			}
			if int(g) != want || a*int(x)+b*int(y) != want {
				t.Fatalf("ExtGcd(%d, %d) = (%d, %d, %d), want g = %d", a, b, g, x, y, want)
			}
		}
	}
}

func gcdRef(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
