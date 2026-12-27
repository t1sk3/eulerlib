package eulerlib_test

// Longer pipelines: eulerlib's iterators wrapped in go-utils streams with
// stream.FromSeq or stream.FromSeq2, and chained from there.

import (
	"fmt"
	"slices"

	"github.com/t1sk3/eulerlib/v5/combinatorics"
	"github.com/t1sk3/eulerlib/v5/digits"
	"github.com/t1sk3/eulerlib/v5/figurate"
	"github.com/t1sk3/eulerlib/v5/primes"
	"github.com/t1sk3/eulerlib/v5/sequences"
	"github.com/t1sk3/go-utils/core/pair"
	"github.com/t1sk3/go-utils/stream"
)

// Project Euler #41: the largest prime that uses each of the digits 1 to n
// once. For n = 8 and 9 the digit sum is divisible by 3, so n <= 7.
func Example_pandigitalPrime() {
	candidates := stream.RangeClosed(1, 7).
		Map(func(n int) []int { return stream.RangeClosed(1, n).ToSlice() }).
		FlatMap(func(ds []int) stream.Stream[[]int] {
			return stream.FromSeq(combinatorics.Permutations(ds))
		}).
		Map(digits.FromDigits[int]).
		Filter(primes.IsPrime[int])
	fmt.Println(stream.Max(candidates).OrZero())
	// Output: 7652413
}

// Project Euler #49: three 4-digit primes in arithmetic progression that
// are permutations of each other. Grouping the primes by their digits
// leaves only small groups to search.
func Example_primePermutations() {
	groups := stream.FromSeq(primes.Between(1000, 9999)).
		GroupBy(digits.Signature[int])

	stream.FromMap(groups).
		Map(func(g pair.Pair[[10]uint8, []int]) []int { return g.Second }).
		Filter(func(ps []int) bool { return len(ps) >= 3 }).
		FlatMap(func(ps []int) stream.Stream[[]int] {
			return stream.FromSeq(combinatorics.Combinations(ps, 3))
		}).
		Filter(func(c []int) bool { return c[1]-c[0] == c[2]-c[1] }).
		Sorted(slices.Compare).
		ForEach(func(c []int) { fmt.Println(c) })
	// Output:
	// [1487 4817 8147]
	// [2969 6299 9629]
}

// The first gap of at least 30 between consecutive primes. The primes are
// endless, but nothing past the answer is searched.
func Example_primeGap() {
	gap := stream.FromSeq(primes.All[int]()).
		Window(2).
		Filter(func(w []int) bool { return w[1]-w[0] >= 30 }).
		FindFirst().
		OrZero()
	fmt.Println(gap)
	// Output: [1327 1361]
}

// Project Euler #71, for denominators up to 8: the fraction directly to the
// left of 3/7. stream.FromSeq2 turns the numerators and denominators into
// pairs.
func Example_fareyNeighbour() {
	left := stream.FromSeq2(sequences.Farey(8)).
		TakeWhile(func(f pair.Pair[int, int]) bool { return f.First*7 < 3*f.Second }).
		FindLast().
		OrZero()
	fmt.Printf("%d/%d\n", left.First, left.Second)
	// Output: 2/5
}

// The triangular numbers below a million that are palindromes, counted by
// their number of digits.
func Example_palindromicTriangulars() {
	counts := stream.FromSeq(figurate.Triangulars[int]()).
		TakeWhile(stream.LessThan(1_000_000)).
		Filter(digits.IsPalindrome[int]).
		CountBy(digits.Count[int])
	fmt.Println(counts)
	// Output: map[1:3 2:2 3:3 4:3 5:2 6:2]
}
