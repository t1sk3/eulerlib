package eulerlib_test

import (
	"slices"
	"testing"

	"github.com/t1sk3/eulerlib/v5/figurate"
	"github.com/t1sk3/eulerlib/v5/numtheory"
	"github.com/t1sk3/eulerlib/v5/primes"
	"github.com/t1sk3/eulerlib/v5/sequences"
)

// Results that are not ok are zero, as they are for a map lookup.
func TestNotOkIsZero(t *testing.T) {
	check := func(name string, ok bool, vs ...int) {
		t.Helper()
		if ok || slices.ContainsFunc(vs, func(v int) bool { return v != 0 }) {
			t.Errorf("%s = %v, %v; want zeros, false", name, vs, ok)
		}
	}
	v, ok := primes.PrevPrime(2)
	check("PrevPrime(2)", ok, v)
	v, ok = numtheory.ModInverse(2, 4)
	check("ModInverse(2, 4)", ok, v)
	v, ok = numtheory.ModInverse(2, 0)
	check("ModInverse(2, 0)", ok, v)
	v, ok = numtheory.ModSqrt(3, 7)
	check("ModSqrt(3, 7)", ok, v)
	v, ok = numtheory.MultiplicativeOrder(2, 4)
	check("MultiplicativeOrder(2, 4)", ok, v)
	v, ok = numtheory.MultiplicativeOrder(2, -1)
	check("MultiplicativeOrder(2, -1)", ok, v)
	v, ok = figurate.PolygonalIndex(3, 5)
	check("PolygonalIndex(3, 5)", ok, v)
	a, b, ok := numtheory.SumOfTwoSquares(3)
	check("SumOfTwoSquares(3)", ok, a, b)
	// The conflict is found after the first congruence was solved.
	a, b, ok = numtheory.CRT([]int{1, 0}, []int{4, 2})
	check("CRT([1 0], [4 2])", ok, a, b)
	if x, y, ok := numtheory.Pell(4); ok || x != nil || y != nil {
		t.Errorf("Pell(4) = %v, %v, %v; want nil, nil, false", x, y, ok)
	}
}

// An empty sequence is an iterator that yields nothing, not a nil function.
func TestEmptyIterators(t *testing.T) {
	for name, s := range map[string][]int{
		"Between(10, 2)": slices.Collect(primes.Between(10, 2)),
		"Between(0, 1)":  slices.Collect(primes.Between(0, 1)),
		"Collatz(0)":     slices.Collect(sequences.Collatz(0)),
	} {
		if len(s) != 0 {
			t.Errorf("%s yielded %v, want nothing", name, s)
		}
	}
}
