package sequences

import (
	"math/big"
	"testing"
)

func TestLinearRecurrenceMod(t *testing.T) {
	// Fibonacci.
	fib := []*big.Int{big.NewInt(0), big.NewInt(1)}
	for len(fib) < 400 {
		fib = append(fib, new(big.Int).Add(fib[len(fib)-1], fib[len(fib)-2]))
	}
	for _, m := range []int64{1, 2, 10, 1_000_000_007, 1<<63 - 1} {
		for n, f := range fib {
			want := new(big.Int).Mod(f, big.NewInt(m)).Int64()
			if got := LinearRecurrenceMod([]int64{1, 1}, []int64{0, 1}, uint64(n), m); got != want {
				t.Fatalf("F(%d) mod %d = %d, want %d", n, m, got, want)
			}
		}
	}
	// The last nine digits of F(10^18), via the Pisano period 1.5·10^9.
	const m = 1_000_000_000
	a := LinearRecurrenceMod([]int{1, 1}, []int{0, 1}, 1_000_000_000_000_000_000, m)
	b := LinearRecurrenceMod([]int{1, 1}, []int{0, 1}, 1_000_000_000_000_000_000%1_500_000_000, m)
	if a != b {
		t.Errorf("F(10^18) mod 10^9 = %d, want %d", a, b)
	}
	// An order-3 recurrence with negative coefficients and terms:
	// a(i) = 2a(i-1) - 3a(i-2) + 5a(i-3).
	coeffs, initial := []int{2, -3, 5}, []int{-1, 4, 2}
	seq := []*big.Int{big.NewInt(-1), big.NewInt(4), big.NewInt(2)}
	for len(seq) < 200 {
		l := len(seq)
		v := new(big.Int).Mul(big.NewInt(2), seq[l-1])
		v.Sub(v, new(big.Int).Mul(big.NewInt(3), seq[l-2]))
		v.Add(v, new(big.Int).Mul(big.NewInt(5), seq[l-3]))
		seq = append(seq, v)
	}
	for n, v := range seq {
		want := int(new(big.Int).Mod(v, big.NewInt(1009)).Int64())
		if got := LinearRecurrenceMod(coeffs, initial, uint64(n), 1009); got != want {
			t.Fatalf("a(%d) mod 1009 = %d, want %d", n, got, want)
		}
	}
	// Order 1 is a power: a(i) = 3a(i-1), a(0) = 1.
	if got := LinearRecurrenceMod([]uint8{3}, []uint8{1}, 100, 251); got != 20 { // 3^100 mod 251
		t.Errorf("3^100 mod 251 = %d", got)
	}
	// A modulus above 2^63.
	const big64 = uint64(18446744073709551557)
	want := new(big.Int).Mod(fib[399], new(big.Int).SetUint64(big64)).Uint64()
	if got := LinearRecurrenceMod([]uint64{1, 1}, []uint64{0, 1}, 399, big64); got != want {
		t.Errorf("F(399) mod %d = %d, want %d", big64, got, want)
	}
	for name, f := range map[string]func(){
		"m = 0":           func() { LinearRecurrenceMod([]int{1}, []int{1}, 5, 0) },
		"no coefficients": func() { LinearRecurrenceMod([]int{}, []int{}, 5, 7) },
		"length mismatch": func() { LinearRecurrenceMod([]int{1, 1}, []int{1}, 5, 7) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s should panic", name)
				}
			}()
			f()
		}()
	}
}
