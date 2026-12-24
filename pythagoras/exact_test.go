package pythagoras

import (
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/t1sk3/eulerlib/v4/internal/mathx"
	"github.com/t1sk3/go-utils/types/constraints"
)

// tripletRef is IsTriplet computed with math/big.
func tripletRef[E constraints.Integer](a, b, c E) bool {
	sq := func(v E) *big.Int {
		var x *big.Int
		if mathx.IsSigned[E]() {
			x = big.NewInt(int64(v))
		} else {
			x = new(big.Int).SetUint64(uint64(v))
		}
		return x.Mul(x, x)
	}
	return new(big.Int).Add(sq(a), sq(b)).Cmp(sq(c)) == 0
}

func checkTriplet[E constraints.Integer](t *testing.T, a, b, c E) {
	t.Helper()
	if got, want := IsTriplet(a, b, c), tripletRef(a, b, c); got != want {
		t.Fatalf("IsTriplet[%T](%d, %d, %d) = %v, want %v", a, a, b, c, got, want)
	}
}

func TestIsTripletOverflow(t *testing.T) {
	checkTriplet[int32](t, 65536, 65536, 0)     // 2^33 wrapped to 0
	checkTriplet[int64](t, 1<<32, 1<<32, 1<<32) // 2^65 and 2^64 both wrapped to 0
	checkTriplet[uint64](t, 1<<32, 1<<32, 1<<32)
	checkTriplet[int64](t, -1<<63, 0, -1<<63)
	checkTriplet[uint64](t, 1<<63, 1<<63, 1<<63)
}

func TestIsTripletSignsAndOrder(t *testing.T) {
	// IsTriplet checks only the equation.
	for _, c := range [][3]int{{3, 4, 5}, {4, 3, 5}, {-3, 4, 5}, {3, -4, -5}, {0, 1, 1}, {0, 0, 0}} {
		if !IsTriplet(c[0], c[1], c[2]) {
			t.Errorf("IsTriplet%v = false", c)
		}
	}
}

// exhaustive checks IsTriplet for every (a, b, c) of an 8-bit type
// against plain int arithmetic, which cannot overflow for those.
func exhaustive[E int8 | uint8](t *testing.T) {
	lo, hi := int(mathx.MinOf[E]()), int(mathx.MaxOf[E]())
	for a := lo; a <= hi; a++ {
		for b := lo; b <= hi; b++ {
			for c := lo; c <= hi; c++ {
				if got := IsTriplet(E(a), E(b), E(c)); got != (a*a+b*b == c*c) {
					t.Fatalf("IsTriplet[%T](%d, %d, %d) = %v", E(0), a, b, c, got)
				}
			}
		}
	}
}

func TestIsTripletExhaustive8(t *testing.T) {
	exhaustive[int8](t)
	exhaustive[uint8](t)
}

func randomTriplets[E constraints.Integer](t *testing.T, r *rand.Rand) {
	lo, hi := mathx.MinOf[E](), mathx.MaxOf[E]()
	edge := []E{lo, lo + 1, 0, 1, hi - 1, hi, hi / 2, lo / 2}
	pick := func() E {
		if r.IntN(4) == 0 {
			return edge[r.IntN(len(edge))]
		}
		return E(r.Uint64())
	}
	for range 100_000 {
		checkTriplet(t, pick(), pick(), pick())
		// Scaled true triplets, to exercise the true branch near the limits.
		k := E(r.Uint64()) / 5
		checkTriplet(t, 3*k, 4*k, 5*k)
	}
}

func TestIsTripletRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	randomTriplets[int16](t, r)
	randomTriplets[uint16](t, r)
	randomTriplets[int32](t, r)
	randomTriplets[uint32](t, r)
	randomTriplets[int64](t, r)
	randomTriplets[uint64](t, r)
	randomTriplets[int](t, r)
	randomTriplets[uint](t, r)
}
