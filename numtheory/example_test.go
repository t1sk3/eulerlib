package numtheory_test

import (
	"fmt"
	"maps"
	"slices"

	"github.com/t1sk3/eulerlib/v5/numtheory"
	"github.com/t1sk3/eulerlib/v5/primes"
	"github.com/t1sk3/go-utils/core/pair"
	"github.com/t1sk3/go-utils/stream"
)

func Example() {
	fmt.Println(numtheory.Divisors(28), numtheory.SumDivisors(28))
	fmt.Println(numtheory.Factorize(360))
	for p, e := range numtheory.Factors(600851475143) { // Project Euler #3
		fmt.Printf("%d^%d;", p, e)
	}
	fmt.Println()
	fmt.Println(numtheory.PowMod(int64(2), 1_000_000, 1_000_000_007))
	fmt.Println(numtheory.ModInverse(int64(3), 11).OrZero())
	// Output:
	// [1 2 4 7 14 28] 28
	// map[2:3 3:2 5:1]
	// 71^1;839^1;1471^1;6857^1;
	// 235042059
	// 4
}

// Project Euler #1: the sum of all multiples of 3 or 5 below 1000.
func ExampleDivisibleByAny() {
	fmt.Println(stream.Sum(stream.Range(1, 1000).Filter(numtheory.DivisibleByAny(3, 5))))
	// Output: 233168
}

// Project Euler #5: the smallest number divisible by every number 1..20.
func ExampleLcmOf() {
	fmt.Println(stream.RangeClosed(1, 20).Collect(numtheory.LcmOf[int]()))
	// Output: 232792560
}

// Project Euler #21: the sum of all amicable numbers under 10000.
func ExampleAmicablePairs() {
	sum := numtheory.AmicablePairs(10_000).Fold(0, func(acc int, p pairOfInts) int {
		return acc + p.First + p.Second
	})
	fmt.Println(sum)
	// Output: 31626
}

func ExampleFactors() {
	m := maps.Collect(numtheory.Factors(360))
	keys := slices.Sorted(maps.Keys(m))
	fmt.Println(keys, m[2])
	// Output: [2 3 5] 3
}

type pairOfInts = pair.Pair[int, int]

// FactorsSPF needs a smallest-prime-factor table that reaches n. Build it
// once with primes.SmallestFactorSieve and reuse it for every n.
func ExampleFactorsSPF() {
	spf := primes.SmallestFactorSieve(1000)
	for _, n := range []int{84, 997} {
		for p, e := range numtheory.FactorsSPF(n, spf) {
			fmt.Printf("%d^%d ", p, e)
		}
		fmt.Println("=", n)
	}
	// Output:
	// 2^2 3^1 7^1 = 84
	// 997^1 = 997
}

// The convergents of √2. The sequence is endless, so stop by breaking out
// of the loop.
func ExampleConvergents() {
	i := 0
	for h, k := range numtheory.Convergents(numtheory.SqrtCFTerms(2)) {
		fmt.Printf("%v/%v\n", h, k)
		if i++; i == 5 {
			break
		}
	}
	// Output:
	// 1/1
	// 3/2
	// 7/5
	// 17/12
	// 41/29
}

// x ≡ 2 (mod 3), x ≡ 3 (mod 5), x ≡ 2 (mod 7). The result pairs the
// solution with the combined modulus, and is empty if there is no
// solution.
func ExampleCRT() {
	if sol, ok := numtheory.CRT([]int{2, 3, 2}, []int{3, 5, 7}).Value(); ok {
		fmt.Println(sol.First, "mod", sol.Second)
	}
	fmt.Println(numtheory.CRT([]int{0, 1}, []int{2, 4}).IsPresent()) // x even and x odd
	// Output:
	// 23 mod 105
	// false
}
