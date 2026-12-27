package figurate

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/t1sk3/go-utils/core/constraints"
)

// checkNth compares NthPolygonal(s, n) with math/big, including whether it
// panics.
func checkNth[E constraints.Integer](t *testing.T, s, n, maxE E) {
	t.Helper()
	toBig := func(v E) *big.Int {
		if v < 0 {
			return big.NewInt(int64(v))
		}
		return new(big.Int).SetUint64(uint64(v))
	}
	bs, bn := toBig(s), toBig(n)
	// ((s-2)n - (s-4))n / 2
	want := new(big.Int).Sub(bs, big.NewInt(2))
	want.Mul(want, bn).Sub(want, bs).Add(want, big.NewInt(4)).Mul(want, bn).Rsh(want, 1)
	got, ok := func() (v E, ok bool) {
		defer func() { ok = recover() == nil }()
		return NthPolygonal(s, n), true
	}()
	if fits := want.Cmp(toBig(maxE)) <= 0; ok != fits || (ok && toBig(got).Cmp(want) != 0) {
		t.Fatalf("NthPolygonal[%T](%d, %d) = %d, ok %v; want %s, fits %v", s, s, n, got, ok, want, fits)
	}
}

func TestNthOverflow(t *testing.T) {
	// Every input of the 8-bit types.
	for s := 3; s <= math.MaxInt8; s++ {
		for n := math.MinInt8; n <= math.MaxInt8; n++ {
			checkNth(t, int8(s), int8(n), math.MaxInt8)
		}
	}
	for s := 3; s <= math.MaxUint8; s++ {
		for n := 0; n <= math.MaxUint8; n++ {
			checkNth(t, uint8(s), uint8(n), math.MaxUint8)
		}
	}
	// The 64-bit types: the limits, and random inputs of every size, so that
	// results on both sides of the limit occur.
	edges := []int64{math.MinInt64, math.MinInt64 + 1, -2, -1, 0, 1, 2, 3, 4, math.MaxInt64 - 1, math.MaxInt64}
	uedges := []uint64{0, 1, 2, 3, 4, 1 << 32, 1<<63 - 1, 1 << 63, 1<<63 + 1, math.MaxUint64 - 1, math.MaxUint64}
	for _, s := range edges {
		for _, n := range edges {
			if s >= 3 {
				checkNth(t, s, n, math.MaxInt64)
			}
		}
	}
	for _, s := range uedges {
		for _, n := range uedges {
			if s >= 3 {
				checkNth(t, s, n, math.MaxUint64)
			}
		}
	}
	r := rand.New(rand.NewPCG(48, 1))
	for range 100_000 {
		s, n := r.Uint64()>>r.IntN(64), r.Uint64()>>r.IntN(64)
		checkNth(t, max(s, 3), n, math.MaxUint64)
		is, in := int64(s>>1), int64(n>>1)
		checkNth(t, max(is, 3), in, math.MaxInt64)
		checkNth(t, max(is, 3), -in, math.MaxInt64)
	}
}

// The functions for one s agree with NthPolygonal, and panic with it.
func TestNthNamedOverflow(t *testing.T) {
	try := func(f func(int16) int16, n int16) (v int16, ok bool) {
		defer func() { ok = recover() == nil }()
		return f(n), true
	}
	for s, f := range map[int16]func(int16) int16{
		3: NthTriangular[int16], 4: NthSquare[int16], 5: NthPentagonal[int16], 6: NthHexagonal[int16],
	} {
		for n := math.MinInt16; n <= math.MaxInt16; n++ {
			got, ok := try(f, int16(n))
			want, wantOK := try(func(n int16) int16 { return NthPolygonal(s, n) }, int16(n))
			if got != want || ok != wantOK {
				t.Fatalf("s = %d, n = %d: got %d %v, want %d %v", s, n, got, ok, want, wantOK)
			}
		}
	}
	if NthPentagonal(-1) != 2 || NthPentagonal(-2) != 7 || NthTriangular(-1) != 0 {
		t.Error("generalized polygonal numbers")
	}
}
