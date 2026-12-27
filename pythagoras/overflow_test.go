package pythagoras

import (
	"math"
	"testing"
)

// The bound checks used to overflow narrow element types and let through
// "triplets" with negative or wrapped members. Every type must yield
// exactly what a wide type yields for the same bound.
func TestNarrowTypesMatchWideOnes(t *testing.T) {
	wantPrim := map[Triplet[int64]]bool{}
	for tr := range PrimitiveTripletsStream[int64](math.MaxInt16).All() {
		wantPrim[tr] = true
	}
	n := 0
	for tr := range PrimitiveTripletsStream[int16](math.MaxInt16).All() {
		n++
		if !wantPrim[Triplet[int64]{int64(tr.A), int64(tr.B), int64(tr.C)}] {
			t.Fatalf("PrimitiveTripletsStream[int16] yielded %v", tr)
		}
	}
	if n != len(wantPrim) {
		t.Errorf("PrimitiveTripletsStream[int16]: %d triplets, want %d", n, len(wantPrim))
	}

	wantPer := map[Triplet[int64]]bool{}
	for tr := range TripletsWithPerimeterAtMostStream[int64](math.MaxInt16).All() {
		wantPer[tr] = true
	}
	n = 0
	for tr := range TripletsWithPerimeterAtMostStream[int16](math.MaxInt16).All() {
		n++
		if !wantPer[Triplet[int64]{int64(tr.A), int64(tr.B), int64(tr.C)}] {
			t.Fatalf("TripletsWithPerimeterAtMostStream[int16] yielded %v", tr)
		}
	}
	if n != len(wantPer) {
		t.Errorf("TripletsWithPerimeterAtMostStream[int16]: %d triplets, want %d", n, len(wantPer))
	}

	if got, want := PrimitiveTripletsStream[uint8](255).Count(), PrimitiveTripletsStream[int](255).Count(); got != want {
		t.Errorf("PrimitiveTripletsStream[uint8](255): %d, want %d", got, want)
	}
	if got, want := TripletsWithPerimeterAtMostStream[int8](127).Count(), TripletsWithPerimeterAtMostStream[int](127).Count(); got != want {
		t.Errorf("TripletsWithPerimeterAtMostStream[int8](127): %d, want %d", got, want)
	}
}

// The rewritten bounds must agree with the plain formulas for every bound.
func TestBoundsMatchBruteForce(t *testing.T) {
	for limit := 0; limit <= 400; limit++ {
		prim, per := 0, 0
		for m := 2; m*m <= limit; m++ {
			for n := 1; n < m; n++ {
				if (m-n)%2 == 0 || gcd(m, n) != 1 {
					continue
				}
				if m*m+n*n <= limit {
					prim++
				}
				if p := 2 * m * (m + n); p <= limit {
					per += limit / p
				}
			}
		}
		if got := PrimitiveTripletsStream(limit).Count(); got != prim {
			t.Fatalf("PrimitiveTripletsStream(%d): %d, want %d", limit, got, prim)
		}
		if got := TripletsWithPerimeterAtMostStream(limit).Count(); got != per {
			t.Fatalf("TripletsWithPerimeterAtMostStream(%d): %d, want %d", limit, got, per)
		}
	}
}
