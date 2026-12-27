// Package primes provides primality testing, sieves and prime iterators.
//
// IsPrime is a deterministic Miller–Rabin test, exact for every 64-bit
// value. Sieve is a bitset sieve of Eratosthenes over a fixed range, and
// All, From and Between are lazy iterators backed by a segmented sieve, so
// they need no upper bound up front:
//
//	for p := range primes.All[int]() { ... } // 2, 3, 5, 7, ...
//
// AllStream, FromStream and BetweenStream return the same primes as go-utils
// Streams:
//
//	stream.Sum(primes.BetweenStream(2, 2_000_000))           // sum of primes up to 2e6
//	primes.AllStream[int]().Filter(digits.IsPalindrome[int]) // palindromic primes
//
// Every sequence in this package can be ranged over any number of times, and
// stops at the largest value of its element type instead of overflowing.
package primes

import (
	"iter"

	"github.com/t1sk3/eulerlib/v5/internal/mathx"
	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/stream"
)

// IsPrime reports whether n is prime. It is exact for every value of every
// integer type (deterministic Miller–Rabin), and false for n < 2.
func IsPrime[E constraints.Integer](n E) bool {
	if n < 2 {
		return false
	}
	return mathx.IsPrime(uint64(n))
}

func isPrime64(n uint64) bool { return mathx.IsPrime(n) }

// NextPrime returns the smallest prime greater than n. It panics if that
// prime does not fit in E (for example NextPrime(uint8(251))).
func NextPrime[E constraints.Integer](n E) E {
	if n < 2 {
		return 2
	}
	maxE := uint64(mathx.MaxOf[E]())
	c := uint64(n) + 1
	if c > 2 && c%2 == 0 {
		c++
	}
	for ; c <= maxE && c >= uint64(n); c += 2 {
		if isPrime64(c) {
			return E(c)
		}
		if c > maxE-2 {
			break
		}
	}
	panic("primes: NextPrime overflows the element type")
}

// PrevPrime returns the largest prime smaller than n. ok is false if there
// is none (n <= 2).
func PrevPrime[E constraints.Integer](n E) (E, bool) {
	if n <= 2 {
		return 0, false
	}
	if n == 3 {
		return E(2), true
	}
	c := uint64(n) - 1
	if c%2 == 0 {
		c--
	}
	for ; c >= 3; c -= 2 {
		if isPrime64(c) {
			return E(c), true
		}
	}
	return E(2), true
}

// All returns every prime in ascending order: 2, 3, 5, 7, ... The sequence
// is endless in practice (it ends at the largest prime that fits in E), so
// break out of the loop when you are done.
func All[E constraints.Integer]() iter.Seq[E] {
	return From(E(2))
}

// AllStream is All as a go-utils Stream.
func AllStream[E constraints.Integer]() stream.Stream[E] {
	return stream.FromSeq(All[E]())
}

// From returns every prime >= n in ascending order, ending at the largest
// prime that fits in E.
func From[E constraints.Integer](n E) iter.Seq[E] {
	return Between(n, mathx.MaxOf[E]())
}

// FromStream is From as a go-utils Stream.
func FromStream[E constraints.Integer](n E) stream.Stream[E] {
	return stream.FromSeq(From[E](n))
}

// Between returns every prime p with lo <= p <= hi, in ascending order.
func Between[E constraints.Integer](lo, hi E) iter.Seq[E] {
	if hi < 2 || lo > hi {
		return func(func(E) bool) {}
	}
	l := uint64(0)
	if lo > 0 {
		l = uint64(lo)
	}
	h := uint64(hi)
	return func(yield func(E) bool) {
		segmented(l, h, func(p uint64) bool { return yield(E(p)) })
	}
}

// BetweenStream is Between as a go-utils Stream.
func BetweenStream[E constraints.Integer](lo, hi E) stream.Stream[E] {
	return stream.FromSeq(Between[E](lo, hi))
}

// UpTo returns every prime <= n, in ascending order.
func UpTo[E constraints.Integer](n E) []E {
	if n < 2 {
		return []E{}
	}
	sv := NewSieve(n)
	out := make([]E, 0, sv.Count())
	for p := range sv.All() {
		out = append(out, p)
	}
	return out
}

// First returns the first n primes. If fewer than n primes fit in E, it
// returns all of those that do.
func First[E constraints.Integer](n int) []E {
	if n <= 0 {
		return []E{}
	}
	out := []E{}
	for p := range All[E]() {
		out = append(out, p)
		if len(out) == n {
			break
		}
	}
	return out
}

// Count returns the number of primes p with lo <= p <= hi.
func Count[E constraints.Integer](lo, hi E) int {
	n := 0
	for range Between(lo, hi) {
		n++
	}
	return n
}

// Sum returns the sum of the primes p with lo <= p <= hi. Like ordinary Go
// arithmetic, it overflows E silently if the sum does not fit.
func Sum[E constraints.Integer](lo, hi E) E {
	var sum E
	for p := range Between(lo, hi) {
		sum += p
	}
	return sum
}

// SmallestFactorSieve returns a table spf of length n+1 where spf[i] is the
// smallest prime factor of i, for i in [0, n]; spf[0] and spf[1] are 0.
// Building it takes O(n log log n); with it, numtheory.FactorizeSPF
// factorizes any number <= n in O(log n). It panics if n < 0.
func SmallestFactorSieve[E constraints.Integer](n E) []E {
	if n < 0 {
		panic("primes: SmallestFactorSieve of a negative number")
	}
	spf := make([]E, uint64(n)+1)
	if n < 2 {
		return spf
	}
	for i := E(2); ; i++ {
		if spf[i] == 0 {
			spf[i] = i
			if i <= n/i {
				for j := i * i; ; j += i {
					if spf[j] == 0 {
						spf[j] = i
					}
					if j > n-i {
						break
					}
				}
			}
		}
		if i == n {
			break
		}
	}
	return spf
}
