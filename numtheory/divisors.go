// Package numtheory provides number-theory functions: divisors and
// divisor sums, prime factorization, gcd/lcm, modular arithmetic, powers
// and roots, arithmetic functions (totient, Möbius), predicate builders, and
// collectors for go-utils' Stream.Collect.
//
// Functions document what they do with zero and negative inputs. As in the
// rest of eulerlib, invalid arguments that are programmer errors (a zero
// modulus, a negative exponent) panic; arithmetic that overflows E wraps
// silently, like ordinary Go arithmetic, unless the documentation says
// otherwise.
package numtheory

import (
	"cmp"
	"iter"
	"math/big"
	"math/bits"
	"slices"

	"github.com/t1sk3/eulerlib/v5/internal/mathx"
	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/core/pair"
	"github.com/t1sk3/go-utils/stream"
)

// Divisors returns every positive divisor of n in ascending order,
// including 1 and n. It returns an empty slice for n < 1. The divisors are
// built from n's prime factorization, so this is fast even for large n.
func Divisors[E constraints.Integer](n E) []E {
	if n < 1 {
		return []E{}
	}
	ds := []E{1}
	for p, e := range Factors(n) {
		k := len(ds)
		pk := E(1)
		for range e {
			pk *= p
			for _, d := range ds[:k] {
				ds = append(ds, d*pk)
			}
		}
	}
	slices.Sort(ds)
	return ds
}

// CountDivisors returns the number of positive divisors of n, computed from
// its prime factorization. It returns 0 for n < 1.
func CountDivisors[E constraints.Integer](n E) int {
	if n < 1 {
		return 0
	}
	c := 1
	for _, e := range Factors(n) {
		c *= e + 1
	}
	return c
}

// SumDivisors returns the sum of the proper divisors of n (every positive
// divisor except n itself). It returns 0 for n <= 1. It is computed from
// n's prime factorization as σ(n) - n in wrapping arithmetic, so the result
// is correct whenever it fits in E, even if σ(n) does not.
func SumDivisors[E constraints.Integer](n E) E {
	if n <= 1 {
		return 0
	}
	sigma := E(1)
	for p, e := range Factors(n) {
		term, pk := E(1), E(1)
		for range e {
			pk *= p
			term += pk
		}
		sigma *= term
	}
	return sigma - n
}

// SigmaSieve returns a table s of length n+1 where s[i] = SumDivisors(i),
// the sum of the proper divisors of i, for every i in [0, n]. It runs in
// O(n log n), much faster than calling SumDivisors for every i when you
// need all of them (Project Euler #21, #23). It panics if n < 0.
func SigmaSieve[E constraints.Integer](n E) []E {
	if n < 0 {
		panic("numtheory: SigmaSieve of a negative number")
	}
	s := make([]E, uint64(n)+1)
	for d := E(1); d <= n/2; d++ {
		for m := 2 * d; ; m += d {
			s[m] += d
			if m > n-d {
				break
			}
		}
	}
	return s
}

// IsAbundant reports whether the proper divisors of n add up to more than
// n. It is false for n <= 0, and exact for every value of E, even when the
// sum itself does not fit in E.
func IsAbundant[E constraints.Integer](n E) bool {
	return n > 0 && aliquotCmp(uint64(n)) > 0
}

// IsDeficient reports whether the proper divisors of n add up to less than
// n. It is false for n <= 0, and exact for every value of E.
func IsDeficient[E constraints.Integer](n E) bool {
	return n > 0 && aliquotCmp(uint64(n)) < 0
}

// IsPerfect reports whether the proper divisors of n add up to exactly n.
// It is false for n <= 0, and exact for every value of E.
func IsPerfect[E constraints.Integer](n E) bool {
	return n > 0 && aliquotCmp(uint64(n)) == 0
}

// aliquotCmp compares the sum of the proper divisors of n >= 1 with n: it
// returns -1, 0 or +1 for a deficient, perfect or abundant n. It works in
// uint64 and falls back to math/big if σ(n) does not fit, so it never
// wraps.
func aliquotCmp(n uint64) int {
	fs := mathx.Factor(n)
	if sigma, ok := sigma64(fs); ok {
		return cmp.Compare(sigma-n, n)
	}
	// σ(n) - n <=> n is σ(n) <=> 2n.
	return sigmaBig(fs).Cmp(new(big.Int).Lsh(new(big.Int).SetUint64(n), 1))
}

// sigma64 returns σ(n), the sum of all divisors of n, from the sorted
// prime factors fs of n (with repeats), and whether it fits in a uint64.
func sigma64(fs []uint64) (uint64, bool) {
	sigma := uint64(1)
	for i := 0; i < len(fs); {
		p := fs[i]
		// term = 1 + p + ... + p^e; every power is <= n, only the sum and
		// the running product can overflow.
		term, pk := uint64(1), uint64(1)
		for ; i < len(fs) && fs[i] == p; i++ {
			pk *= p
			var carry uint64
			if term, carry = bits.Add64(term, pk, 0); carry != 0 {
				return 0, false
			}
		}
		hi, lo := bits.Mul64(sigma, term)
		if hi != 0 {
			return 0, false
		}
		sigma = lo
	}
	return sigma, true
}

// sigmaBig is sigma64 in math/big, for when σ(n) does not fit in a uint64.
func sigmaBig(fs []uint64) *big.Int {
	sigma := big.NewInt(1)
	for i := 0; i < len(fs); {
		p := new(big.Int).SetUint64(fs[i])
		term, pk := big.NewInt(1), big.NewInt(1)
		for q := fs[i]; i < len(fs) && fs[i] == q; i++ {
			term.Add(term, pk.Mul(pk, p))
		}
		sigma.Mul(sigma, term)
	}
	return sigma
}

// aliquot64 returns the sum of the proper divisors of n >= 1, σ(n) - n,
// and whether it fits in a uint64.
func aliquot64(n uint64) (uint64, bool) {
	fs := mathx.Factor(n)
	if sigma, ok := sigma64(fs); ok {
		return sigma - n, true
	}
	s := sigmaBig(fs)
	s.Sub(s, new(big.Int).SetUint64(n))
	return s.Uint64(), s.IsUint64()
}

// IsAmicable reports whether n is part of an amicable pair: m =
// SumDivisors(n) differs from n and SumDivisors(m) == n. It is false for
// n <= 0. Both sums are computed exactly in uint64, falling back to
// math/big where σ(n) does not fit, so the partner need not fit in E:
// IsAmicable(uint8(220)) is true although its partner is 284. The one
// limit is a partner of 2^64 or more, which cannot be checked within 64
// bits; IsAmicable reports false for such an n.
func IsAmicable[E constraints.Integer](n E) bool {
	if n <= 0 {
		return false
	}
	u := uint64(n)
	m, ok := aliquot64(u)
	if !ok || m == u || m == 0 {
		return false
	}
	back, ok := aliquot64(m)
	return ok && back == u
}

// AmicablePairs returns every amicable pair (a, b) with a < b < limit, in
// ascending order of a (Project Euler #21). It uses SigmaSieve, so it needs
// O(limit) memory.
func AmicablePairs[E constraints.Integer](limit E) iter.Seq2[E, E] {
	return func(yield func(E, E) bool) {
		if limit <= 2 {
			return
		}
		s := SigmaSieve(limit - 1)
		for a := E(2); a < limit; a++ {
			if b := s[a]; b > a && b < limit && s[b] == a {
				if !yield(a, b) {
					return
				}
			}
		}
	}
}

// AmicablePairsStream is AmicablePairs as a go-utils Stream of pairs.
func AmicablePairsStream[E constraints.Integer](limit E) stream.Stream[pair.Pair[E, E]] {
	return stream.FromSeq2(AmicablePairs[E](limit))
}
