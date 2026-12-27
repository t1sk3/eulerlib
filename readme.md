# eulerlib

eulerlib is a Go library of number theory and combinatorics: primes and sieves, factorization, divisors, modular arithmetic, digits, figurate numbers, continued fractions, and lazy iterators over permutations, combinations and partitions. It is written for people solving [Project Euler](https://projecteuler.net/) problems in Go; most of it is general integer arithmetic that works outside Project Euler too. Functions are generic over Go's integer types.

```
go get github.com/t1sk3/eulerlib/v5
```

It requires Go 1.27 or later.

## Quick start

```go
fmt.Println(primes.IsPrime(uint64(18446744073709551557))) // the largest 64-bit prime
fmt.Println(numtheory.Factorize(int64(360)))
fmt.Println(primes.Pi(int64(10_000_000_000))) // primes below 10^10, without enumerating them
fmt.Println(stream.FromSeq(primes.All[int]()).Filter(digits.IsPalindrome[int]).Limit(8).ToSlice())
// Output:
// true
// map[2:3 3:2 5:1]
// 455052511
// [2 3 5 7 11 101 131 151]
```

The imports are `github.com/t1sk3/eulerlib/v5/{digits,numtheory,primes}` and `github.com/t1sk3/go-utils/stream`. Every package has runnable examples on [pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5).

## Packages

| Package | Covers |
|---|---|
| [`primes`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/primes) | Primality (deterministic Miller–Rabin), bitset sieve, segmented-sieve prime iterators, smallest-factor table, prime counting and summing without enumeration |
| [`numtheory`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/numtheory) | Divisors and divisor sums, factorization (Pollard's rho), gcd/lcm, modular arithmetic, powers and roots, totient/Möbius, multiplicative order, modular square roots, continued fractions, Pell's equation, predicate builders, collectors |
| [`combinatorics`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/combinatorics) | Factorials, binomials (also mod p), Catalan/Stirling/Bell numbers, partitions, coin-change counts, lazy permutations, combinations, subsets and Cartesian products |
| [`digits`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/digits) | Digit slices and sums, reversal, rotations, digit permutations, palindromes, pandigital checks, concatenation, base conversion |
| [`fibonacci`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/fibonacci) | Fibonacci iterators and n-th terms, including `big.Int` by fast doubling |
| [`figurate`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/figurate) | Triangular, square, pentagonal, hexagonal and s-gonal numbers, exact tests, iterators |
| [`sequences`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/sequences) | Collatz sequences, Farey sequences, happy numbers, digit chains, linear recurrences mod m |
| [`pythagoras`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/pythagoras) | Pythagorean triplets and triplet iterators by Euclid's formula |
| [`paths`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/paths) | Best path sums through triangles and grids |
| [`roman`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/roman) | Roman numerals |
| [`geometry`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/geometry) | Colinearity and quadrants of 2D points, axial hex-grid coordinates |
| [`memo`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5/memo) | Memoization of functions of one to three arguments, including a goroutine-safe one |

[docs/reference.md](docs/reference.md) lists every function in one line each.

Tools for working on a problem, such as progress bars, a stopwatch and scatter plots of intermediate results, are in the separate [workbench](workbench/README.md) module, `github.com/t1sk3/eulerlib/workbench/v2`. eulerlib does not depend on it.

## Iterators and streams

Sequences are returned as standard library iterators, `iter.Seq[E]`, or `iter.Seq2` where each element has two parts, so you can `range` over them and use them with `slices` and `maps`. They are lazy, start over each time you range over them, and stop at the largest value of their element type instead of overflowing:

```go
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
```

When you want `Filter`, `Map`, `Limit` and the rest, wrap an iterator in a [go-utils](https://pkg.go.dev/github.com/t1sk3/go-utils/stream) stream with `stream.FromSeq`:

```go
fmt.Println(stream.FromSeq(primes.All[int]()).TakeWhile(stream.LessThan(30)).ToSlice())
fmt.Println(stream.FromSeq(fibonacci.All[uint8]()).FindLast().OrZero()) // the largest that fits
```

Longer pipelines are where a stream pays off. Each step is lazy, so this reads only as many primes as it needs:

```go
// Which twin primes add up to a perfect square? The first four sums:
sums := stream.FromSeq(primes.All[int]()).
	Window(2).
	Filter(func(w []int) bool { return w[1]-w[0] == 2 }).
	Map(func(w []int) int { return w[0] + w[1] }).
	Filter(numtheory.IsSquare[int]).
	Limit(4).
	ToSlice()
fmt.Println(sums)
```

More of these are in [example_streams_test.go](example_streams_test.go).

For an `iter.Seq2`, such as `Factors` or `Farey`, `stream.FromSeq2` gives a stream of `pair.Pair` values.

Functions that may have no result return `(value, ok)`, as a map lookup does. `optional.OfOk` turns that into a go-utils `Optional`:

```go
inv, ok := numtheory.ModInverse(3, 11)
fmt.Println(inv, ok)
fmt.Println(optional.OfOk(primes.PrevPrime(2)).OrElse(-1))
```

Common reductions are collectors, and predicates are plain `func(E) bool` values, so they also work with `slices.IndexFunc` and similar functions:

```go
fmt.Println(stream.RangeClosed(1, 10).Collect(numtheory.LcmOf[int]()))
fmt.Println(stream.Sum(stream.Range(1, 10).Filter(numtheory.DivisibleByAny(3, 5))))
```

Enumerations such as `Permutations` never modify their input. They yield a new slice per element, which you may keep, and they compute only as far as you read:

```go
for p := range combinatorics.Permutations([]int{1, 2, 3}) {
	if p[0] == 3 {
		fmt.Println(p)
		break // nothing past this permutation is computed
	}
}
```

`stream.Sum`, `stream.Max` and a few others are package functions, because they need a constraint on the element type. The rest (`Map`, `Filter`, `Fold`, `Collect`, ...) are methods.

## Overflow and exactness

What a function does with values near the limits of its type depends on what it returns.

**Exact for every value of the type.**
- **Predicates and `(value, ok)` results.** `primes.IsPrime`, `numtheory.IsSquare`, the `figurate.Is*` tests, `IsAbundant`, `IsDeficient`, `IsPerfect`, `IsAmicable`, `pythagoras.IsTriplet`, `geometry.AreColinear`, `ModInverse`, `CRT`, `MultiplicativeOrder` and `ModSqrt` never give a wrong answer because an intermediate value overflowed. They use 128-bit arithmetic, or math/big where needed.
- **Factorization.** `Factors`, `Factorize`, `Divisors`, `CountDivisors` and `Totient` are fast for every 64-bit value.
- **Modular arithmetic and roots.** `MulMod` and `PowMod` are exact for any modulus that fits in the type, and so are `Isqrt` and `Iroot`.
- **Prime counts.** `primes.Pi`, and `primes.SumUpTo`, which returns a `*big.Int`.

There are two documented exceptions. `IsAmicable` reports false when the partner is 2^64 or more. `Gcd`, `ExtGcd` and `Abs` return the minimum of a signed type unchanged when the true result, 2^(bits-1), does not fit.

**Wraps silently.** Functions that build a number larger than their arguments wrap, as ordinary Go arithmetic does. Examples are `numtheory.Pow`, `Lcm` and `SquareOfSum`, `combinatorics.Factorial`, the `figurate.Nth*` functions, `digits.FromDigits`, `Reverse`, `Concat`, `Rotations` and `PowerSum`, `primes.Sum`, and the `numtheory.Product` collector. `SumProperDivisors` and `SumOfSquares` are correct whenever their result fits. When a result may not fit, use a wider type or the `*Big` variant: `FactorialBig`, `PowBig`, `fibonacci.NthBig`, `digits.SumBigInt`.

**Panics.** Programmer errors panic, and each doc comment lists its panics. Examples are a zero or negative modulus, a negative exponent, a base out of range, a negative sieve limit, and a non-prime modulus for `ModSqrt`. A few functions also panic where wrapping would return a wrong value with no way to tell: `primes.NextPrime`, `primes.Nth` and `fibonacci.Nth` when the result does not fit in the type, `sequences.Collatz` when the next term would overflow, and `combinatorics.PermutationCount` beyond `int`.

**Sequences stop** at the largest value of their element type instead of overflowing: `primes.All`, `fibonacci.All`, the `figurate` sequences.

## Choosing the right function

Several questions have more than one answer in eulerlib. The times below are medians on an Apple M5 (macOS, Go 1.27). [docs/performance.md](docs/performance.md) has the full results and the command to reproduce them.

| If you need | Use | Rather than | Measured |
|---|---|---|---|
| Primality of a few values, or of values scattered over a wide range | `primes.IsPrime` | a sieve | 12 ns below 10^4, 36 ns for a 32-bit value, 0.6 µs for a 64-bit value |
| Primality of many values in a known range [0, n] | `primes.NewSieve(n)`, then `Has` or `IsPrime` (n/16 bytes) | `IsPrime` per value | every n ≤ 10^7: 9.9 ms against 244 ms |
| The primes in a range, in order, perhaps far from 0 or with no upper bound | `primes.Between`, `From` or `All` (segmented sieve, 32 KiB at a time) | `IsPrime` per value | a window of 10^6 at 10^12: 3.3 ms against 309 ms |
| Only how many primes there are, or their sum | `primes.Pi(n)`, `primes.SumUpTo(n)` | `primes.Count`, `primes.Sum` | up to 10^7: 98 µs against 10.6 ms (count), 128 µs against 10.6 ms (sum) |
| φ(n) for one n | `numtheory.Totient(n)` | | |
| φ(i) for every i ≤ n | `numtheory.TotientSieve(n)` | `Totient` per value | n = 10^6: 3.8 ms against 131 ms |
| The factorization of one n | `numtheory.Factors(n)` | | |
| The factorizations of every i ≤ n | `primes.SmallestFactorSieve(n)` once, then `numtheory.FactorsSPF(i, spf)` (n+1 elements of E) | `Factors` per value | n = 10^6: 18.6 ms against 134 ms, including the table |

## Dependencies and stability

eulerlib follows [semantic versioning](https://semver.org/). Within v5, exported functions keep their signatures; a breaking change would be released as v6 with a new import path. A corrected wrong result is a bug fix, and is listed in [CHANGELOG.md](CHANGELOG.md).

**Why it is already at v5.** eulerlib's early releases were tagged before the project followed the rules Go modules use for versions. Some v1 tags were not complete version numbers. Two v2 tags had the wrong module path, and the v2 patch releases were tagged out of order. v3 and v4 came 11 days apart while the API settled. v5 follows go-utils v0.9.0, which moved the types eulerlib's API uses to new import paths, and drops the deprecated workbench wrappers. The major version number is therefore higher than the amount of change behind it. Every release follows the checklist in [CONTRIBUTING.md](CONTRIBUTING.md), and CI rejects incompatible API changes. [CHANGELOG.md](CHANGELOG.md#before-v300) has the details.

The public API uses types from [go-utils](https://github.com/t1sk3/go-utils): `stream.Collector` (returned by `numtheory.Product`, `GcdOf` and `LcmOf` and by `digits.SumOf`) from `github.com/t1sk3/go-utils/stream`, the type constraints from `github.com/t1sk3/go-utils/core`, and `vector.Vec2`/`Vec3` from `github.com/t1sk3/go-utils/geometry`. go-utils is at v0, and under semantic versioning a v0 module may change incompatibly in any release. What that means for you:

- eulerlib requires go-utils v0.9.0, core v0.1.0 and geometry v0.1.0. If your module requires a newer go-utils, Go uses that version for eulerlib too. If that release changed something eulerlib uses, eulerlib stops compiling until eulerlib is updated.
- The methods you call on a stream made with `stream.FromSeq`, or on a returned `vector.Vec2`, belong to go-utils. When eulerlib moves to a newer go-utils, those methods can change even though eulerlib's own signatures stay the same. This happened in v3.1.0, where go-utils v0.6 turned `stream.Map` and similar functions into methods. The changelog lists every go-utils upgrade.

These go-utils modules are eulerlib's only dependencies.

## Project Euler spoilers

Some functions do most of the work of a specific Project Euler problem, and their doc comments name it (for example "Project Euler #14"). [docs/reference.md](docs/reference.md) does the same. [`example_euler_test.go`](example_euler_test.go) contains complete solutions with their answers. If you want to solve the problems yourself, skip that file and the problem numbers.

## More documentation

- [docs/reference.md](docs/reference.md): every function, by package
- [docs/upgrading.md](docs/upgrading.md): upgrading from v4 and v3
- [docs/performance.md](docs/performance.md): benchmarks
- [CHANGELOG.md](CHANGELOG.md)
- [CONTRIBUTING.md](CONTRIBUTING.md)

## License

[MIT](LICENSE)
