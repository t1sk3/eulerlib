package eulerlib_test

// The code in readme.md, as runnable examples: go test checks that each
// snippet compiles and prints what the readme says. Change both together.

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/t1sk3/eulerlib/v5/combinatorics"
	"github.com/t1sk3/eulerlib/v5/digits"
	"github.com/t1sk3/eulerlib/v5/fibonacci"
	"github.com/t1sk3/eulerlib/v5/numtheory"
	"github.com/t1sk3/eulerlib/v5/primes"
	"github.com/t1sk3/go-utils/core/optional"
	"github.com/t1sk3/go-utils/stream"
)

// readme.md, "Quick start".
func Example_readmeQuickStart() {
	fmt.Println(primes.IsPrime(uint64(18446744073709551557))) // the largest 64-bit prime
	fmt.Println(numtheory.Factorize(int64(360)))
	fmt.Println(primes.Pi(int64(10_000_000_000))) // primes below 10^10, without enumerating them
	fmt.Println(stream.FromSeq(primes.All[int]()).Filter(digits.IsPalindrome[int]).Limit(8).ToSlice())
	// Output:
	// true
	// map[2:3 3:2 5:1]
	// 455052511
	// [2 3 5 7 11 101 131 151]
}

// readme.md, "Iterators and streams".
func Example_readmeIterators() {
	for p := range primes.All[int]() {
		if p > 7 {
			break
		}
		fmt.Println(p)
	}
	for p, e := range numtheory.Factors(360) {
		fmt.Println(p, e) // prime, exponent
	}
	fmt.Println(maps.Collect(numtheory.Factors(360)))

	fmt.Println(stream.FromSeq(primes.All[int]()).TakeWhile(stream.LessThan(30)).ToSlice())
	fmt.Println(stream.FromSeq(fibonacci.All[uint8]()).FindLast().OrZero()) // the largest that fits

	inv, ok := numtheory.ModInverse(3, 11)
	fmt.Println(inv, ok)
	fmt.Println(optional.OfOk(primes.PrevPrime(2)).OrElse(-1))

	fmt.Println(stream.RangeClosed(1, 10).Collect(numtheory.LcmOf[int]()))
	fmt.Println(stream.Sum(stream.Range(1, 10).Filter(numtheory.DivisibleByAny(3, 5))))

	for p := range combinatorics.Permutations([]int{1, 2, 3}) {
		if p[0] == 3 {
			fmt.Println(p)
			break // nothing past this permutation is computed
		}
	}
	// Output:
	// 2
	// 3
	// 5
	// 7
	// 2 3
	// 3 2
	// 5 1
	// map[2:3 3:2 5:1]
	// [2 3 5 7 11 13 17 19 23 29]
	// 233
	// 4 true
	// -1
	// 2520
	// 23
	// [3 1 2]
}

// readme.md, "Iterators and streams": chaining.
func Example_readmeChaining() {
	// Which twin primes add up to a perfect square? The first four sums:
	sums := stream.FromSeq(primes.All[int]()).
		Window(2).
		Filter(func(w []int) bool { return w[1]-w[0] == 2 }).
		Map(func(w []int) int { return w[0] + w[1] }).
		Filter(numtheory.IsSquare[int]).
		Limit(4).
		ToSlice()
	fmt.Println(sums)
	// Output: [36 144 1764 2304]
}

// TestReadmeSnippetsAreExamples fails if a Go snippet in readme.md is not
// part of an example above, so that the readme cannot drift from code that
// is compiled and checked.
func TestReadmeSnippetsAreExamples(t *testing.T) {
	readme, err := os.ReadFile("readme.md")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("example_readme_test.go")
	if err != nil {
		t.Fatal(err)
	}
	normalize := func(s string) string {
		var lines []string
		for l := range strings.Lines(s) {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
		return strings.Join(lines, "\n")
	}
	examples := normalize(string(src))
	snippets := regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(readme), -1)
	if len(snippets) == 0 {
		t.Fatal("no Go snippets found in readme.md")
	}
	for _, m := range snippets {
		if !strings.Contains(examples, normalize(m[1])) {
			t.Errorf("readme.md snippet is not in example_readme_test.go:\n%s", m[1])
		}
	}
}
