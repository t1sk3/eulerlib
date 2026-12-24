package mathx

import (
	"math/big"
	"math/bits"
	"slices"
)

// mrBases are the first 12 primes. Using all of them as Miller–Rabin
// witnesses is deterministic for every n < 318665857834031151167461
// (about 3.18e23), which covers uint64.
var mrBases = [...]uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}

// IsPrime reports whether n is prime, using deterministic Miller–Rabin.
// It is exact for every uint64.
func IsPrime(n uint64) bool {
	if n < 2 {
		return false
	}
	for _, p := range mrBases {
		if n%p == 0 {
			return n == p
		}
	}
	if n < 41*41 {
		return true
	}
	if n < 1<<32 {
		return isPrime32(n)
	}
	d := n - 1
	s := bits.TrailingZeros64(d)
	d >>= s
outer:
	for _, a := range mrBases {
		x := PowMod(a, d, n)
		if x == 1 || x == n-1 {
			continue
		}
		for r := 1; r < s; r++ {
			x = MulMod(x, x, n)
			if x == n-1 {
				continue outer
			}
		}
		return false
	}
	return true
}

// isPrime32 is IsPrime for an odd n < 2^32 with no factor below 41. The
// bases 2, 7 and 61 are a deterministic Miller–Rabin test for every
// n < 4759123141, and every product of two residues is below 2^64, so plain
// uint64 arithmetic replaces the 128-bit MulMod.
func isPrime32(n uint64) bool {
	d := n - 1
	s := bits.TrailingZeros64(d)
	d >>= s
outer:
	for _, a := range [...]uint64{2, 7, 61} {
		// x = a^d mod n.
		x, b := uint64(1), a
		for e := d; e > 0; e >>= 1 {
			if e&1 == 1 {
				x = x * b % n
			}
			b = b * b % n
		}
		if x == 1 || x == n-1 {
			continue
		}
		for r := 1; r < s; r++ {
			x = x * x % n
			if x == n-1 {
				continue outer
			}
		}
		return false
	}
	return true
}

// Factor returns the prime factors of n with repeats, in ascending order
// (nil for n < 2). It trial-divides by small primes, then splits what is
// left with Pollard's rho (Brent's variant), so it is fast for every
// uint64, including products of two large primes.
func Factor(n uint64) []uint64 {
	if n < 2 {
		return nil
	}
	var out []uint64
	for n%2 == 0 {
		out = append(out, 2)
		n /= 2
	}
	for p := uint64(3); p < 1000 && p <= n/p; p += 2 {
		for n%p == 0 {
			out = append(out, p)
			n /= p
		}
	}
	if n > 1 {
		out = splitInto(out, n)
	}
	slices.Sort(out)
	return out
}

// splitInto appends the prime factors of n > 1, which has no factor below
// 1000, to out.
func splitInto(out []uint64, n uint64) []uint64 {
	if n < 1000*1000 || IsPrime(n) {
		return append(out, n)
	}
	d := rho(n)
	return splitInto(splitInto(out, d), n/d)
}

// rho returns a non-trivial factor of the odd composite n, using Pollard's
// rho with Brent's cycle detection and batched gcds.
func rho(n uint64) uint64 {
	const batch = 128
	for c := uint64(1); ; c++ {
		f := func(x uint64) uint64 {
			s := MulMod(x, x, n) + c
			if s >= n || s < c { // reduce mod n, also if the addition wrapped
				s -= n
			}
			return s
		}
		var x, ys uint64
		y, q, g := uint64(2), uint64(1), uint64(1)
		for r := uint64(1); g == 1; r *= 2 {
			x = y
			for range r {
				y = f(y)
			}
			for k := uint64(0); k < r && g == 1; k += batch {
				ys = y
				for range min(batch, r-k) {
					y = f(y)
					q = MulMod(q, diff(x, y), n)
				}
				g = gcd(q, n)
			}
		}
		if g == n {
			// The batch overshot: redo it one step at a time.
			for g = 1; g == 1; {
				ys = f(ys)
				g = gcd(diff(x, ys), n)
			}
		}
		if g != n {
			return g
		}
	}
}

func diff(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}

func gcd(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// IsPrime128 reports whether n is prime. It is exact for every n below
// 318665857834031151167461 (about 3.18e23), the bound below which
// Miller–Rabin with the first 12 primes as bases is deterministic; that
// covers every number of up to 23 digits. For n < 2^64 it is IsPrime;
// above, it uses math/big and allocates.
func IsPrime128(n U128) bool {
	if n.Hi == 0 {
		return IsPrime(n.Lo)
	}
	for _, p := range mrBases {
		if bits.Rem64(n.Hi, n.Lo, p) == 0 {
			return false // n > p
		}
	}
	nb := new(big.Int).SetUint64(n.Hi)
	nb.Lsh(nb, 64).Or(nb, new(big.Int).SetUint64(n.Lo))
	one := big.NewInt(1)
	nm1 := new(big.Int).Sub(nb, one)
	s := nm1.TrailingZeroBits()
	d := new(big.Int).Rsh(nm1, s)
	a, x := new(big.Int), new(big.Int)
outer:
	for _, p := range mrBases {
		x.Exp(a.SetUint64(p), d, nb)
		if x.Cmp(one) == 0 || x.Cmp(nm1) == 0 {
			continue
		}
		for r := uint(1); r < s; r++ {
			x.Mul(x, x).Mod(x, nb)
			if x.Cmp(nm1) == 0 {
				continue outer
			}
		}
		return false
	}
	return true
}
