package numtheory

import (
	"math/rand/v2"
	"testing"

	"github.com/t1sk3/eulerlib/v5/primes"
)

func TestMultiplicativeOrder(t *testing.T) {
	for m := 1; m <= 300; m++ {
		for a := -3; a <= 2*m; a++ {
			want, ok := 0, false
			if Gcd(a, m) == 1 {
				x := ((a % m) + m) % m
				for k, p := 1, x%m; ; k, p = k+1, p*x%m {
					if p == 1%m {
						want, ok = k, true
						break
					}
				}
			}
			got, gotOK := MultiplicativeOrder(a, m)
			if gotOK != ok || got != want {
				t.Fatalf("MultiplicativeOrder(%d, %d) = %d %v, want %d %v", a, m, got, gotOK, want, ok)
			}
		}
	}
	for _, m := range []int{0, -7} {
		if k, ok := MultiplicativeOrder(3, m); ok {
			t.Errorf("MultiplicativeOrder(3, %d) = %d, want not ok", m, k)
		}
	}
	// 2^61-1 is prime and 2 has order 61 modulo it.
	if got, ok := MultiplicativeOrder(uint64(2), 1<<61-1); !ok || got != 61 {
		t.Errorf("order of 2 mod 2^61-1 = %d %v, want 61", got, ok)
	}
	if got, ok := MultiplicativeOrder(uint8(3), 250); !ok || got != 100 {
		t.Errorf("order of 3 mod 250 [uint8] = %d %v, want 100", got, ok)
	}
}

func TestRecurringCycleLength(t *testing.T) {
	brute := func(d int) int {
		seen := map[int]int{}
		for r, i := 1%d, 0; ; r, i = r*10%d, i+1 {
			if r == 0 {
				return 0
			}
			if j, ok := seen[r]; ok {
				return i - j
			}
			seen[r] = i
		}
	}
	best, bestD := 0, 0
	for d := 1; d < 1000; d++ {
		got := RecurringCycleLength(d)
		if got != brute(d) || RecurringCycleLength(-d) != got {
			t.Fatalf("RecurringCycleLength(%d) = %d, want %d", d, got, brute(d))
		}
		if got > best {
			best, bestD = got, d
		}
	}
	if bestD != 983 {
		t.Errorf("Euler #26: longest cycle below 1000 at d = %d, want 983", bestD)
	}
	if RecurringCycleLength(int8(-128)) != 0 || RecurringCycleLength(uint8(7)) != 6 {
		t.Error("RecurringCycleLength on narrow types")
	}
	defer func() {
		if recover() == nil {
			t.Error("RecurringCycleLength(0) should panic")
		}
	}()
	RecurringCycleLength(0)
}

func TestJacobiModSqrtPrimitiveRoot(t *testing.T) {
	for _, p := range primes.UpTo(400) {
		squares := map[int]bool{}
		for x := range p {
			squares[x*x%p] = true
		}
		for a := -p; a < 2*p; a++ {
			r := ((a % p) + p) % p
			root, ok := ModSqrt(a, p)
			if ok != squares[r] {
				t.Fatalf("ModSqrt(%d, %d) ok = %v, want %v", a, p, ok, squares[r])
			}
			if ok && (root*root%p != r || root > p-root && root != 0) {
				t.Fatalf("ModSqrt(%d, %d) = %d", a, p, root)
			}
			if p > 2 {
				want := -1
				if r == 0 {
					want = 0
				} else if squares[r] {
					want = 1
				}
				if got := Jacobi(a, p); got != want {
					t.Fatalf("Jacobi(%d, %d) = %d, want %d", a, p, got, want)
				}
			}
		}
		g := PrimitiveRoot(p)
		if ord, ok := MultiplicativeOrder(g, p); p > 2 && (!ok || ord != p-1) {
			t.Fatalf("PrimitiveRoot(%d) = %d has order %d %v", p, g, ord, ok)
		}
		for h := 2; h < g; h++ {
			if ord, _ := MultiplicativeOrder(h, p); ord == p-1 {
				t.Fatalf("PrimitiveRoot(%d) = %d, but %d is smaller", p, g, h)
			}
		}
	}
	// Jacobi is multiplicative in the modulus.
	for n := 1; n < 200; n += 2 {
		for a := range 60 {
			want := 1
			for _, p := range PrimeFactors(n) {
				want *= Jacobi(a, p)
			}
			if got := Jacobi(a, n); got != want {
				t.Fatalf("Jacobi(%d, %d) = %d, want %d", a, n, got, want)
			}
		}
	}
	// Large primes, including one with a big power of two in p-1.
	for _, p := range []uint64{18446744073709551557, 18446744069414584321, 1_000_000_007} {
		for range 200 {
			x := rand.Uint64N(p)
			a := MulMod(x, x, p)
			root, ok := ModSqrt(a, p)
			if !ok || MulMod(root, root, p) != a {
				t.Fatalf("ModSqrt(%d, %d) = %d %v", a, p, root, ok)
			}
		}
	}
	for name, f := range map[string]func(){
		"ModSqrt composite":  func() { ModSqrt(2, 15) },
		"PrimitiveRoot comp": func() { PrimitiveRoot(15) },
		"Jacobi even":        func() { Jacobi(3, 8) },
		"Jacobi negative":    func() { Jacobi(3, -7) },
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
