// Package fibonacci provides the Fibonacci numbers F(0) = 0, F(1) = 1,
// F(n) = F(n-1) + F(n-2), as iterators and as single terms, with
// arbitrary-precision variants backed by math/big.
package fibonacci

import (
	"iter"
	"math/big"

	"github.com/t1sk3/eulerlib/v5/internal/mathx"
	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/stream"
)

// All returns the Fibonacci numbers 0, 1, 1, 2, 3, 5, ... that fit in E,
// and ends at the largest one: All[int64]() has 93 elements, F(0) to
// F(92), and All[uint8]() ends at 233:
//
//	for f := range fibonacci.All[int]() {
//		if f > 4_000_000 {
//			break
//		}
//	}
//
// The sequence can be ranged over any number of times.
func All[E constraints.Integer]() iter.Seq[E] {
	return func(yield func(E) bool) {
		maxE := mathx.MaxOf[E]()
		a, b := E(0), E(1)
		for {
			if !yield(a) {
				return
			}
			if a > maxE-b { // a+b would overflow: b is the last one that fits
				yield(b)
				return
			}
			a, b = b, a+b
		}
	}
}

// AllStream is All as a go-utils Stream.
func AllStream[E constraints.Integer]() stream.Stream[E] {
	return stream.FromSeq(All[E]())
}

// AllBig returns every Fibonacci number, 0, 1, 1, 2, ..., as a *big.Int.
// The sequence is endless, so break out of the loop when you are done. Each element
// is a new *big.Int that the caller may keep or modify.
func AllBig() iter.Seq[*big.Int] {
	return func(yield func(*big.Int) bool) {
		a, b := big.NewInt(0), big.NewInt(1)
		for {
			if !yield(new(big.Int).Set(a)) {
				return
			}
			a.Add(a, b)
			a, b = b, a
		}
	}
}

// AllBigStream is AllBig as a go-utils Stream.
func AllBigStream() stream.Stream[*big.Int] {
	return stream.FromSeq(AllBig())
}

// First returns F(0), ..., F(n-1). If some of those do not fit in E, it
// returns only the ones that do.
func First[E constraints.Integer](n int) []E {
	if n <= 0 {
		return []E{}
	}
	out := []E{}
	for v := range All[E]() {
		out = append(out, v)
		if len(out) == n {
			break
		}
	}
	return out
}

// Nth returns F(n). It panics if n < 0 or F(n) does not fit in E (use
// NthBig for those).
func Nth[E constraints.Integer](n int) E {
	if n < 0 {
		panic("fibonacci: Nth with negative n")
	}
	i := 0
	for v := range All[E]() {
		if i == n {
			return v
		}
		i++
	}
	panic("fibonacci: Nth overflows the element type")
}

// NthBig returns F(n) as a *big.Int, using fast doubling in O(log n)
// multiplications. It panics if n < 0.
func NthBig(n int64) *big.Int {
	if n < 0 {
		panic("fibonacci: NthBig with negative n")
	}
	// Invariant: a = F(k), b = F(k+1), walking k through the bits of n.
	a, b := big.NewInt(0), big.NewInt(1)
	t1, t2 := new(big.Int), new(big.Int)
	for i := 62; i >= 0; i-- {
		// F(2k) = F(k) * (2F(k+1) - F(k)); F(2k+1) = F(k)^2 + F(k+1)^2
		t1.Lsh(b, 1).Sub(t1, a).Mul(t1, a)
		t2.Mul(a, a)
		b.Mul(b, b).Add(b, t2)
		a.Set(t1)
		if n>>i&1 == 1 {
			a.Add(a, b)
			a, b = b, a
		}
	}
	return a
}

// IndexOfFirstWithDigits returns the smallest n >= 1 such that F(n) has at
// least d decimal digits (Project Euler #25). It panics if d < 1.
func IndexOfFirstWithDigits(d int) int {
	if d < 1 {
		panic("fibonacci: IndexOfFirstWithDigits needs d >= 1")
	}
	threshold := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(d-1)), nil)
	a, b := big.NewInt(1), big.NewInt(1) // F(1), F(2)
	n := 1
	for a.Cmp(threshold) < 0 {
		a.Add(a, b)
		a, b = b, a
		n++
	}
	return n
}
