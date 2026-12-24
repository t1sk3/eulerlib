package sequences

import (
	"testing"
)

func TestIsHappy(t *testing.T) {
	happy := []int{1, 7, 10, 13, 19, 23, 28, 31, 32, 44, 49, 68, 70, 79, 82, 86, 91, 94, 97, 100}
	i := 0
	for n := -3; n <= 100; n++ {
		want := i < len(happy) && happy[i] == n
		if want {
			i++
		}
		if IsHappy(n) != want {
			t.Errorf("IsHappy(%d) = %v", n, !want)
		}
	}
	// Euler #92 at a smaller scale: starting numbers below 10^5 that
	// arrive at 89, i.e. are not happy.
	unhappy := 0
	for n := 1; n < 100_000; n++ {
		if !IsHappy(n) {
			unhappy++
		}
	}
	if unhappy != 85623 {
		t.Errorf("unhappy numbers below 10^5: %d, want 85623", unhappy)
	}
	// The largest uint64 is handled without overflow (it is not happy).
	if IsHappy(uint64(1<<64 - 1)) {
		t.Error("IsHappy(2^64-1)")
	}
}

func TestChainLength(t *testing.T) {
	fact := [10]int{1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880}
	next := func(n int) int {
		s := 0
		for ; n > 0; n /= 10 {
			s += fact[n%10]
		}
		return s
	}
	for n, want := range map[int]int{145: 1, 169: 3, 871: 2, 69: 5, 78: 4, 540: 2} {
		if got := ChainLength(n, next); got != want {
			t.Errorf("ChainLength(%d) = %d, want %d", n, got, want)
		}
	}
	if got := ChainLength("a", func(s string) string {
		if len(s) == 4 {
			return "aa"
		}
		return s + "a"
	}); got != 4 {
		t.Errorf("ChainLength over strings = %d", got)
	}
}
