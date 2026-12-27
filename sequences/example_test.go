package sequences_test

import (
	"fmt"
	"slices"

	"github.com/t1sk3/eulerlib/v5/combinatorics"
	"github.com/t1sk3/eulerlib/v5/sequences"
)

func Example() {
	fmt.Println(slices.Collect(sequences.Collatz(6)), sequences.CollatzLength(27))
	// Output: [6 3 10 5 16 8 4 2 1] 112
}

// Project Euler #14: the starting number under one million with the
// longest Collatz chain.
func ExampleLongestCollatz() {
	start, length := sequences.LongestCollatz(1_000_000)
	fmt.Println(start, length)
	// Output: 837799 525
}

// The Fibonacci numbers are a(i) = a(i-1) + a(i-2) with a(0) = 0 and
// a(1) = 1: coeffs lists the multipliers of a(i-1), a(i-2), ..., and
// initial lists a(0), a(1), ....
func ExampleLinearRecurrenceMod() {
	fib := func(n uint64) int { return sequences.LinearRecurrenceMod([]int{1, 1}, []int{0, 1}, n, 1_000_000_007) }
	fmt.Println(fib(10), fib(1_000_000_000_000_000_000))
	// Output: 55 209783453
}

// The digit-factorial chain from 69: 69 → 363600 → 1454 → 169 → 363601 →
// 1454, five distinct terms.
func ExampleChainLength() {
	fmt.Println(sequences.ChainLength(69, combinatorics.DigitFactorialSum[int]))
	// Output: 5
}

func ExampleFarey() {
	for a, b := range sequences.Farey(3) {
		fmt.Printf("%d/%d ", a, b)
	}
	// Output: 0/1 1/3 1/2 2/3 1/1
}
