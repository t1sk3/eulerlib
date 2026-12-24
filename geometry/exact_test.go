package geometry

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/t1sk3/eulerlib/v5/internal/mathx"
	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/geometry/vector"
)

// colinearRef is AreColinear computed with math/big.
func colinearRef(x1, y1, x2, y2, x3, y3 int64) bool {
	b := func(v int64) *big.Int { return big.NewInt(v) }
	dx2 := new(big.Int).Sub(b(x2), b(x1))
	dy2 := new(big.Int).Sub(b(y2), b(y1))
	dx3 := new(big.Int).Sub(b(x3), b(x1))
	dy3 := new(big.Int).Sub(b(y3), b(y1))
	l := new(big.Int).Mul(dx2, dy3)
	r := new(big.Int).Mul(dy2, dx3)
	return l.Cmp(r) == 0
}

func checkColinear[E constraints.Signed](t *testing.T, c [6]E) {
	t.Helper()
	p1, p2, p3 := vector.Of2(c[0], c[1]), vector.Of2(c[2], c[3]), vector.Of2(c[4], c[5])
	want := colinearRef(int64(c[0]), int64(c[1]), int64(c[2]), int64(c[3]), int64(c[4]), int64(c[5]))
	if got := AreColinear(p1, p2, p3); got != want {
		t.Fatalf("AreColinear(%v, %v, %v) = %v, want %v", p1, p2, p3, got, want)
	}
	h1, h2, h3 := HexOf(c[0], c[1]), HexOf(c[2], c[3]), HexOf(c[4], c[5])
	if got := HexAreColinear(h1, h2, h3); got != want {
		t.Fatalf("HexAreColinear(%v, %v, %v) = %v, want %v", h1, h2, h3, got, want)
	}
}

func TestAreColinearOverflow(t *testing.T) {
	const p = 1 << 32
	checkColinear(t, [6]int64{0, 0, p, 0, 0, p}) // was true: 2^64 wrapped to 0
	checkColinear(t, [6]int32{0, 0, 1 << 16, 0, 0, 1 << 16})
	checkColinear(t, [6]int64{math.MinInt64, math.MinInt64, math.MaxInt64, math.MaxInt64, 0, 0})
	checkColinear(t, [6]int64{math.MinInt64, 0, math.MaxInt64, 1, math.MaxInt64, 0}) // differences overflow int64
}

// boundary returns values of E near its limits and near 0.
func boundary[E constraints.Signed]() []E {
	lo, hi := mathx.MinOf[E](), mathx.MaxOf[E]()
	return []E{lo, lo + 1, lo / 2, -2, -1, 0, 1, 2, hi / 2, hi - 1, hi}
}

func colinearBoundaries[E constraints.Signed](t *testing.T) {
	vs := boundary[E]()
	var c [6]E
	var rec func(i int)
	rec = func(i int) {
		if i == 6 {
			checkColinear(t, c)
			return
		}
		for _, v := range vs {
			c[i] = v
			rec(i + 1)
		}
	}
	rec(0)
}

func TestAreColinearBoundaries(t *testing.T) {
	if testing.Short() {
		t.Skip("11^6 cases per type")
	}
	colinearBoundaries[int8](t)
	colinearBoundaries[int16](t)
	colinearBoundaries[int32](t)
	colinearBoundaries[int64](t)
	colinearBoundaries[int](t)
}

func TestAreColinearRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 200_000 {
		var c8 [6]int8
		var c64 [6]int64
		for i := range c64 {
			c8[i] = int8(r.Uint64())
			// Mix full-range values with small ones, so that colinear
			// triples (which random full-range points almost never are)
			// also occur.
			switch r.IntN(3) {
			case 0:
				c64[i] = int64(r.Uint64())
			case 1:
				c64[i] = int64(r.IntN(5) - 2)
			default:
				c64[i] = int64(r.Uint64()>>1) | math.MinInt64*int64(r.IntN(2))
			}
		}
		checkColinear(t, c8)
		checkColinear(t, c64)
		// A point on the line through two others, scaled so that the
		// differences need the full 64 bits.
		k := int64(r.IntN(3) + 1)
		dx, dy := int64(r.Uint64()>>3), int64(r.Uint64()>>3)
		checkColinear(t, [6]int64{-dx, -dy, 0, 0, k * dx, k * dy})
	}
}
