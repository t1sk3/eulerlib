package digits

import (
	"github.com/t1sk3/eulerlib/v4/internal/mathx"
	"github.com/t1sk3/go-utils/types/constraints"
)

// Rotations returns the rotations of the decimal digits of |n|, starting
// with |n| itself and moving the leading digit to the end each time:
// Rotations(197) is [197 971 719] (Project Euler #35). There is one per
// digit, so repeated digits give repeated values. A rotation that starts
// with zeros loses them: Rotations(109) is [109 91 910].
//
// Like Reverse, a rotation that does not fit in E wraps silently: for
// int8, Rotations(127) contains 271 - 256 = 15. This includes uint64 values
// of 20 digits, whose rotations can exceed 2^64 (for 11111111111111111113,
// the last rotation 31111111111111111111 wraps). primes.IsCircular does not
// have this limit.
func Rotations[E constraints.Integer](n E) []E {
	u := mathx.Abs64(n)
	c := Count(u)
	pow := uint64(1) // the place value of the leading digit
	for range c - 1 {
		pow *= 10
	}
	out := make([]E, c)
	for i := range out {
		out[i] = E(u)
		u = u%pow*10 + u/pow
	}
	return out
}

// Signature returns how often each decimal digit occurs in |n|:
// Signature(n)[d] is the number of digits d. Two numbers are digit
// permutations of each other exactly when their signatures are equal, and
// a signature is comparable, so it works as a map key for grouping numbers
// by their digits (Project Euler #49, #62).
func Signature[E constraints.Integer](n E) [10]uint8 {
	var sig [10]uint8
	u := mathx.Abs64(n)
	for {
		sig[u%10]++
		u /= 10
		if u == 0 {
			return sig
		}
	}
}

// IsPermutation reports whether |a| and |b| have the same decimal digits
// in some order (Project Euler #52, #70).
func IsPermutation[E constraints.Integer](a, b E) bool {
	return Signature(a) == Signature(b)
}
