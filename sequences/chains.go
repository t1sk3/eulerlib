package sequences

import (
	"github.com/t1sk3/go-utils/types/constraints"
)

// IsHappy reports whether n is a happy number: replacing it by the sum of
// the squares of its digits, over and over, reaches 1 (7 → 49 → 97 → 130
// → 10 → 1). Every other positive number falls into the cycle through 4,
// which also contains 89 (Project Euler #92). It is false for n <= 0.
func IsHappy[E constraints.Integer](n E) bool {
	if n <= 0 {
		return false
	}
	u := uint64(n)
	for u != 1 && u != 4 {
		var s uint64
		for ; u > 0; u /= 10 {
			s += (u % 10) * (u % 10)
		}
		u = s
	}
	return u == 1
}

// ChainLength returns the number of distinct terms in the chain start,
// next(start), next(next(start)), ... before a term repeats (Project Euler
// #74: 69 → 363600 → 1454 → 169 → 363601 → 1454 has five). It remembers
// every term, and does not return if the chain never repeats.
func ChainLength[T comparable](start T, next func(T) T) int {
	seen := map[T]struct{}{}
	for v := start; ; v = next(v) {
		if _, ok := seen[v]; ok {
			return len(seen)
		}
		seen[v] = struct{}{}
	}
}
