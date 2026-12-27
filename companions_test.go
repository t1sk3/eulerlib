package eulerlib_test

import (
	"fmt"
	"iter"
	"slices"
	"testing"

	"github.com/t1sk3/eulerlib/v5/combinatorics"
	"github.com/t1sk3/eulerlib/v5/fibonacci"
	"github.com/t1sk3/eulerlib/v5/figurate"
	"github.com/t1sk3/eulerlib/v5/geometry"
	"github.com/t1sk3/eulerlib/v5/numtheory"
	"github.com/t1sk3/eulerlib/v5/primes"
	"github.com/t1sk3/eulerlib/v5/pythagoras"
	"github.com/t1sk3/eulerlib/v5/sequences"
	"github.com/t1sk3/go-utils/core/pair"
	"github.com/t1sk3/go-utils/stream"
)

// limit bounds how much of each sequence is compared; several are endless.
const limit = 50

// same compares the first elements of an iterator and of its Stream
// companion. fmt is used so that elements of any type can be compared.
func same[E any](t *testing.T, name string, seq iter.Seq[E], s stream.Stream[E]) {
	t.Helper()
	var got []E
	for v := range seq {
		if got = append(got, v); len(got) == limit {
			break
		}
	}
	want := s.Limit(limit).ToSlice()
	if len(got) == 0 || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: iterator gave %v, stream gave %v", name, got, want)
	}
}

func pairs[A, B any](seq iter.Seq2[A, B]) iter.Seq[pair.Pair[A, B]] {
	return func(yield func(pair.Pair[A, B]) bool) {
		for a, b := range seq {
			if !yield(pair.Of(a, b)) {
				return
			}
		}
	}
}

// Every function that generates a sequence has a Stream companion that
// yields the same elements.
func TestStreamCompanions(t *testing.T) {
	items := []int{3, 1, 2, 1}
	same(t, "Permutations", combinatorics.Permutations(items), combinatorics.PermutationsStream(items))
	same(t, "LexPermutations", combinatorics.LexPermutations(items), combinatorics.LexPermutationsStream(items))
	same(t, "Combinations", combinatorics.Combinations(items, 2), combinatorics.CombinationsStream(items, 2))
	same(t, "Subsets", combinatorics.Subsets(items), combinatorics.SubsetsStream(items))
	same(t, "CartesianProduct", combinatorics.CartesianProduct(items, items), combinatorics.CartesianProductStream(items, items))
	same(t, "KPermutations", combinatorics.KPermutations(items, 2), combinatorics.KPermutationsStream(items, 2))
	same(t, "CombinationsWithReplacement", combinatorics.CombinationsWithReplacement(items, 2), combinatorics.CombinationsWithReplacementStream(items, 2))
	same(t, "Partitions", combinatorics.Partitions(7), combinatorics.PartitionsStream(7))

	same(t, "fibonacci.All", fibonacci.All[int](), fibonacci.AllStream[int]())
	same(t, "fibonacci.AllBig", fibonacci.AllBig(), fibonacci.AllBigStream())

	same(t, "Triangulars", figurate.Triangulars[int](), figurate.TriangularsStream[int]())
	same(t, "Squares", figurate.Squares[int](), figurate.SquaresStream[int]())
	same(t, "Pentagonals", figurate.Pentagonals[int](), figurate.PentagonalsStream[int]())
	same(t, "Hexagonals", figurate.Hexagonals[int](), figurate.HexagonalsStream[int]())
	same(t, "Polygonals", figurate.Polygonals(8), figurate.PolygonalsStream(8))

	h := geometry.HexOf(1, 2)
	same(t, "HexRing", geometry.HexRing(h, 2), geometry.HexRingStream(h, 2))

	same(t, "AmicablePairs", pairs(numtheory.AmicablePairs(10_000)), numtheory.AmicablePairsStream(10_000))

	same(t, "primes.All", primes.All[int](), primes.AllStream[int]())
	same(t, "primes.From", primes.From(1000), primes.FromStream(1000))
	same(t, "primes.Between", primes.Between(10, 100), primes.BetweenStream(10, 100))
	sv := primes.NewSieve(100)
	same(t, "Sieve.All", sv.All(), sv.AllStream())

	same(t, "PrimitiveTriplets", pythagoras.PrimitiveTriplets(100), pythagoras.PrimitiveTripletsStream(100))
	same(t, "TripletsWithPerimeterAtMost", pythagoras.TripletsWithPerimeterAtMost(200), pythagoras.TripletsWithPerimeterAtMostStream(200))

	same(t, "Farey", pairs(sequences.Farey(7)), sequences.FareyStream(7))
	same(t, "Collatz", sequences.Collatz(27), sequences.CollatzStream(27))
}

// An empty range is an iterator that yields nothing, not a nil function.
func TestEmptyIterators(t *testing.T) {
	for _, s := range [][]int{
		slices.Collect(primes.Between(10, 2)),
		slices.Collect(primes.Between(0, 1)),
		slices.Collect(sequences.Collatz(0)),
	} {
		if len(s) != 0 {
			t.Errorf("got %v, want nothing", s)
		}
	}
}
