package numtheory

import (
	"math"
	"math/big"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestIrootPerfectPower(t *testing.T) {
	check := func(n uint64, k int) {
		r := Iroot(n, k)
		lo := new(big.Int).Exp(new(big.Int).SetUint64(r), big.NewInt(int64(k)), nil)
		hi := new(big.Int).SetUint64(r)
		hi.Exp(hi.Add(hi, big.NewInt(1)), big.NewInt(int64(k)), nil)
		bn := new(big.Int).SetUint64(n)
		if lo.Cmp(bn) > 0 || hi.Cmp(bn) <= 0 {
			t.Fatalf("Iroot(%d, %d) = %d", n, k, r)
		}
	}
	for k := 1; k <= 70; k++ {
		for _, n := range []uint64{0, 1, 2, 3, 7, 8, 9, 26, 27, 28, 1 << 32, math.MaxUint64, math.MaxUint64 - 1, 1 << 63} {
			check(n, k)
		}
		for range 300 {
			check(rand.Uint64()>>rand.IntN(64), k)
		}
		// Exact powers and their neighbours.
		for b := uint64(2); b < 50; b++ {
			if p := powOrZero(b, k); p != 0 {
				check(p, k)
				check(p-1, k)
				check(p+1, k)
			}
		}
	}
	if Iroot(int8(127), 2) != 11 || Iroot(uint8(255), 3) != 6 {
		t.Error("Iroot on narrow types")
	}
	for n := range 20000 {
		wantB, wantK := 0, 0
		for k := 14; k >= 2 && wantK == 0; k-- {
			for b := 2; ; b++ {
				p := Pow(b, k)
				if p == n {
					wantB, wantK = b, k
				}
				if p >= n {
					break
				}
			}
		}
		b, k, ok := PerfectPower(n)
		if b != wantB || k != wantK || ok != (wantK != 0) {
			t.Fatalf("PerfectPower(%d) = %d %d %v, want %d %d", n, b, k, ok, wantB, wantK)
		}
	}
	if b, k, ok := PerfectPower(uint64(1) << 63); !ok || b != 2 || k != 63 {
		t.Errorf("PerfectPower(2^63) = %d %d %v", b, k, ok)
	}
	if b, k, ok := PerfectPower(uint64(4294967295) * 4294967295); !ok || b != 4294967295 || k != 2 {
		t.Errorf("PerfectPower((2^32-1)^2) = %d %d %v", b, k, ok)
	}
	if _, _, ok := PerfectPower(-8); ok {
		t.Error("PerfectPower(-8) should be false")
	}
}

func TestSumOfTwoSquares(t *testing.T) {
	for n := -2; n < 5000; n++ {
		wantA, wantB, want := 0, 0, false
		for a := 0; a*a*2 <= n && !want; a++ {
			if b := Isqrt(n - a*a); b*b == n-a*a {
				wantA, wantB, want = a, b, true
			}
		}
		got, ok := SumOfTwoSquares(n).Value()
		if ok != want || got.First != wantA || got.Second != wantB {
			t.Fatalf("SumOfTwoSquares(%d) = %v %v, want (%d, %d) %v", n, got, ok, wantA, wantB, want)
		}
	}
	for n := 0; n <= 255; n++ {
		a, okA := SumOfTwoSquares(uint8(n)).Value()
		b, okB := SumOfTwoSquares(n).Value()
		if okA != okB || int(a.First) != b.First || int(a.Second) != b.Second {
			t.Fatalf("SumOfTwoSquares[uint8](%d) = %v %v", n, a, okA)
		}
	}
	// A prime ≡ 1 (mod 4) is a sum of two squares; one ≡ 3 (mod 4) is not.
	if p, ok := SumOfTwoSquares(uint64(1_000_000_009 * 4)).Value(); !ok || p.First*p.First+p.Second*p.Second != 4_000_000_036 {
		t.Errorf("SumOfTwoSquares(4·(1e9+9)) = %v %v", p, ok)
	}
	if SumOfTwoSquares(1_000_000_007).IsPresent() {
		t.Error("1e9+7 ≡ 3 (mod 4) is not a sum of two squares")
	}
}

func TestDivisorCountSieve(t *testing.T) {
	d := DivisorCountSieve(5000)
	if len(d) != 5001 || d[0] != 0 {
		t.Fatalf("DivisorCountSieve(5000): len %d, d[0] = %d", len(d), d[0])
	}
	for i := 1; i <= 5000; i++ {
		if d[i] != CountDivisors(i) {
			t.Fatalf("d[%d] = %d, want %d", i, d[i], CountDivisors(i))
		}
	}
	for i, v := range DivisorCountSieve(uint8(255)) {
		if int(v) != CountDivisors(i) {
			t.Fatalf("uint8 d[%d] = %d", i, v)
		}
	}
	if got := DivisorCountSieve(int8(127)); len(got) != 128 || got[120] != 16 {
		t.Errorf("DivisorCountSieve[int8](127)")
	}
	if got := DivisorCountSieve(0); !slices.Equal(got, []int{0}) {
		t.Errorf("DivisorCountSieve(0) = %v", got)
	}
}
