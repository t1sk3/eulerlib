package sequences

import (
	"iter"

	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/core/pair"
	"github.com/t1sk3/go-utils/stream"
)

// Farey returns the Farey sequence of order n: every fraction a/b in
// lowest terms with 0 <= a/b <= 1 and b <= n, in ascending order, as
// (numerator, denominator) pairs from (0, 1) to (1, 1). Farey(3) yields
// 0/1, 1/3, 1/2, 2/3, 1/1 (Project Euler #71–73). Each term follows from
// the two before it, so nothing is sorted or stored. It is empty for
// n < 1.
func Farey[E constraints.Integer](n E) iter.Seq2[E, E] {
	return func(yield func(E, E) bool) {
		if n < 1 {
			return
		}
		// uint64 keeps the intermediate values (up to 2n) from
		// overflowing a narrow E.
		N := uint64(n)
		a, b, c, d := uint64(0), uint64(1), uint64(1), N
		if !yield(E(a), E(b)) {
			return
		}
		for c <= N {
			k := (N + b) / d
			a, b, c, d = c, d, k*c-a, k*d-b
			if !yield(E(a), E(b)) {
				return
			}
		}
	}
}

// FareyStream is Farey as a go-utils Stream of pairs.
func FareyStream[E constraints.Integer](n E) stream.Stream[pair.Pair[E, E]] {
	return stream.FromSeq2(Farey[E](n))
}
