package mathx

import (
	"math/big"
	"math/rand/v2"
	"testing"
)

func u128Of(b *big.Int) U128 {
	lo := new(big.Int).And(b, new(big.Int).SetUint64(^uint64(0))).Uint64()
	return U128{new(big.Int).Rsh(b, 64).Uint64(), lo}
}

func TestIsPrime128(t *testing.T) {
	check := func(b *big.Int) {
		t.Helper()
		if got, want := IsPrime128(u128Of(b)), b.ProbablyPrime(20); got != want {
			t.Fatalf("IsPrime128(%s) = %v, want %v", b, got, want)
		}
	}
	r := rand.New(rand.NewPCG(7, 8))
	primes := 0
	for range 20_000 {
		// Odd values of 65 to 77 bits (10^20 < 2^67).
		b := new(big.Int).SetUint64(r.Uint64() | 1)
		b.Or(b, new(big.Int).Lsh(new(big.Int).SetUint64(1+r.Uint64()>>(64-uint(1+r.IntN(13)))), 64))
		check(b)
		if b.ProbablyPrime(20) {
			primes++
		}
	}
	if primes < 100 {
		t.Fatalf("only %d primes among the random values", primes)
	}
	// Semiprimes of two 33- to 38-bit primes, and values below 2^64.
	for range 2_000 {
		p := new(big.Int).SetUint64(r.Uint64()>>26 | 1<<32)
		q := new(big.Int).SetUint64(r.Uint64()>>26 | 1<<32)
		for !p.ProbablyPrime(20) {
			p.Add(p, big.NewInt(1))
		}
		for !q.ProbablyPrime(20) {
			q.Add(q, big.NewInt(1))
		}
		check(new(big.Int).Mul(p, q))
		check(new(big.Int).SetUint64(r.Uint64()))
	}
	// 2^89 - 1 is a Mersenne prime; 2^67 - 1 is not.
	check(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 89), big.NewInt(1)))
	check(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 67), big.NewInt(1)))
	// The smallest strong pseudoprime to the first 12 prime bases is the
	// documented bound: IsPrime128 calls it prime, wrongly but as
	// documented.
	psp, _ := new(big.Int).SetString("318665857834031151167461", 10)
	if !IsPrime128(u128Of(psp)) || psp.ProbablyPrime(20) {
		t.Error("318665857834031151167461 should be the first 12-base strong pseudoprime")
	}
}

func TestMul128AndSignedDiff(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	edge := []uint64{0, 1, 2, 1 << 63, ^uint64(0), ^uint64(0) - 1}
	for i := range 10_000 {
		a, b := r.Uint64(), r.Uint64()
		if i < len(edge)*len(edge) {
			a, b = edge[i/len(edge)], edge[i%len(edge)]
		}
		want := new(big.Int).Mul(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
		if got := Mul128(a, b); got != u128Of(want) {
			t.Fatalf("Mul128(%d, %d) = %v, want %s", a, b, got, want)
		}
		x, y := int64(a), int64(b)
		d := new(big.Int).Sub(big.NewInt(x), big.NewInt(y))
		neg, mag := SignedDiff(x, y)
		if neg != (d.Sign() < 0) || mag != new(big.Int).Abs(d).Uint64() || !new(big.Int).Abs(d).IsUint64() {
			t.Fatalf("SignedDiff(%d, %d) = (%v, %d), want %s", x, y, neg, mag, d)
		}
	}
}
