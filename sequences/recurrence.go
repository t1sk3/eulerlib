package sequences

import (
	"github.com/t1sk3/eulerlib/v4/internal/mathx"
	"github.com/t1sk3/go-utils/types/constraints"
)

// LinearRecurrenceMod returns a(n) mod m for the sequence defined by its
// first k terms, initial = a(0), ..., a(k-1), and the recurrence
//
//	a(i) = coeffs[0]·a(i-1) + coeffs[1]·a(i-2) + ... + coeffs[k-1]·a(i-k)
//
// It raises the k×k companion matrix to the n-th power by repeated
// squaring, O(k³ log n), so n can be astronomically large: the Fibonacci
// numbers modulo m are LinearRecurrenceMod([]int{1, 1}, []int{0, 1}, n,
// m). Negative coefficients and terms are reduced into [0, m) first. It
// panics if m <= 0, or coeffs and initial are empty or of different
// lengths.
func LinearRecurrenceMod[E constraints.Integer](coeffs, initial []E, n uint64, m E) E {
	k := len(coeffs)
	if m <= 0 {
		panic("sequences: LinearRecurrenceMod modulus must be positive")
	}
	if k == 0 || len(initial) != k {
		panic("sequences: LinearRecurrenceMod needs as many initial terms as coefficients")
	}
	mod := uint64(m)
	reduce := func(x E) uint64 { return mathx.Reduce(x, m) }
	if n < uint64(k) {
		return E(reduce(initial[n]))
	}
	addMod := func(x, y uint64) uint64 {
		s := x + y
		if s >= mod || s < x { // also if the addition wrapped
			s -= mod
		}
		return s
	}
	mul := func(x, y [][]uint64) [][]uint64 {
		z := make([][]uint64, k)
		for i := range z {
			z[i] = make([]uint64, k)
			for l := range k {
				if x[i][l] == 0 {
					continue
				}
				for j := range k {
					z[i][j] = addMod(z[i][j], mathx.MulMod(x[i][l], y[l][j], mod))
				}
			}
		}
		return z
	}
	// The companion matrix maps (a(i-1), ..., a(i-k)) to (a(i), ...,
	// a(i-k+1)).
	base := make([][]uint64, k)
	result := make([][]uint64, k)
	for i := range k {
		base[i] = make([]uint64, k)
		result[i] = make([]uint64, k)
		result[i][i] = 1 % mod
		if i > 0 {
			base[i][i-1] = 1 % mod
		}
	}
	for j, c := range coeffs {
		base[0][j] = reduce(c)
	}
	for e := n - uint64(k-1); e > 0; e >>= 1 {
		if e&1 == 1 {
			result = mul(result, base)
		}
		base = mul(base, base)
	}
	// a(n) is the first entry of result · (a(k-1), ..., a(0)).
	var s uint64
	for j := range k {
		s = addMod(s, mathx.MulMod(result[0][j], reduce(initial[k-1-j]), mod))
	}
	return E(s)
}
