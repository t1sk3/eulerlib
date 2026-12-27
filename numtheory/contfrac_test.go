package numtheory

import (
	"math"
	"math/big"
	"slices"
	"testing"
)

func TestSqrtContinuedFraction(t *testing.T) {
	a0, period := SqrtContinuedFraction(23)
	if a0 != 4 || !slices.Equal(period, []int{1, 3, 1, 8}) {
		t.Errorf("√23 = [%d; %v]", a0, period)
	}
	if a0, period := SqrtContinuedFraction(49); a0 != 7 || len(period) != 0 {
		t.Errorf("√49 = [%d; %v]", a0, period)
	}
	odd := 0
	for n := 2; n <= 10000; n++ {
		a0, period := SqrtContinuedFraction(n)
		if a0 != Isqrt(n) {
			t.Fatalf("a0 of √%d = %d", n, a0)
		}
		if IsSquare(n) {
			continue
		}
		// The period ends in 2·a0 and is a palindrome before that.
		l := len(period)
		if period[l-1] != 2*a0 || !isPalindrome(period[:l-1]) {
			t.Fatalf("√%d = [%d; %v]", n, a0, period)
		}
		if l%2 == 1 {
			odd++
		}
	}
	if odd != 1322 {
		t.Errorf("Euler #64: %d odd periods, want 1322", odd)
	}
	if a0, period := SqrtContinuedFraction(uint8(255)); a0 != 15 || !slices.Equal(period, []uint8{1, 30}) {
		t.Errorf("√255 [uint8] = [%d; %v]", a0, period)
	}
	if a0, period := SqrtContinuedFraction(uint64(math.MaxUint64)); a0 != math.MaxUint32 || !slices.Equal(period, []uint64{1, 2 * math.MaxUint32}) {
		t.Errorf("√(2^64-1) = [%d; %v]", a0, period)
	}
}

func isPalindrome(a []int) bool {
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		if a[i] != a[j] {
			return false
		}
	}
	return true
}

func TestConvergents(t *testing.T) {
	// √2: 1/1, 3/2, 7/5, 17/12, 41/29
	want := [][2]int64{{1, 1}, {3, 2}, {7, 5}, {17, 12}, {41, 29}}
	i := 0
	for h, k := range Convergents(SqrtCFTerms(2)) {
		if h.Int64() != want[i][0] || k.Int64() != want[i][1] {
			t.Fatalf("convergent %d of √2 = %s/%s", i, h, k)
		}
		h.SetInt64(0) // the caller owns the values
		if i++; i == len(want) {
			break
		}
	}
	// Euler #57: expansions of √2 whose numerator has more digits.
	count, i := 0, 0
	for h, k := range Convergents(SqrtCFTerms(2)) {
		if i > 0 && len(h.String()) > len(k.String()) {
			count++
		}
		if i++; i > 1000 {
			break
		}
	}
	if count != 153 {
		t.Errorf("Euler #57 = %d, want 153", count)
	}
	// Euler #65: digit sum of the numerator of the 100th convergent of e.
	i = 0
	for h := range Convergents(ECFTerms()) {
		if i++; i == 100 {
			sum := 0
			for _, c := range h.String() {
				sum += int(c - '0')
			}
			if sum != 272 {
				t.Errorf("Euler #65 = %d, want 272", sum)
			}
			break
		}
	}
	// A finite continued fraction: 415/93 = [4; 2, 6, 7].
	var last [2]string
	n := 0
	for h, k := range Convergents(slices.Values([]uint8{4, 2, 6, 7})) {
		last = [2]string{h.String(), k.String()}
		n++
	}
	if n != 4 || last != [2]string{"415", "93"} {
		t.Errorf("[4; 2, 6, 7] = %v after %d terms", last, n)
	}
	// A square's terms stop after a0.
	n = 0
	for range SqrtCFTerms(9) {
		n++
	}
	if n != 1 {
		t.Errorf("SqrtCFTerms(9) has %d terms", n)
	}
}

func TestPell(t *testing.T) {
	for d := -1; d <= 400; d++ {
		sol, ok := pellPair(d).Value()
		if ok != (d > 0 && !IsSquare(d)) {
			t.Fatalf("Pell(%d) present = %v", d, ok)
		}
		if !ok {
			continue
		}
		x, y := sol.First, sol.Second
		lhs := new(big.Int).Mul(x, x)
		lhs.Sub(lhs, new(big.Int).Mul(new(big.Int).Mul(y, y), big.NewInt(int64(d))))
		if lhs.Cmp(big.NewInt(1)) != 0 || y.Sign() <= 0 {
			t.Fatalf("Pell(%d) = (%s, %s)", d, x, y)
		}
		// Minimal: no smaller y works (checked where that is cheap).
		if y.IsInt64() && y.Int64() < 3000 {
			for yy := int64(1); yy < y.Int64(); yy++ {
				if IsSquare(int64(d)*yy*yy + 1) {
					t.Fatalf("Pell(%d) = (%s, %s) is not minimal: y = %d works", d, x, y, yy)
				}
			}
		}
	}
	if got := pellPair(61).OrZero(); got.First.String() != "1766319049" || got.Second.String() != "226153980" {
		t.Errorf("Pell(61) = %v", got)
	}
	// Euler #66: the d <= 1000 with the largest minimal x.
	best, bestD := new(big.Int), 0
	for d := 2; d <= 1000; d++ {
		if sol, ok := pellPair(d).Value(); ok && sol.First.Cmp(best) > 0 {
			best, bestD = sol.First, d
		}
	}
	if bestD != 661 {
		t.Errorf("Euler #66 = %d, want 661", bestD)
	}
	if !pellPair(uint8(255)).IsPresent() || pellPair(uint8(225)).IsPresent() {
		t.Error("Pell on uint8")
	}
}
