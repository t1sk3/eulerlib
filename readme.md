# eulerlib

eulerlib is a Go library of number theory and combinatorics: primes and sieves, factorization, divisors, modular arithmetic, digits, figurate numbers, continued fractions, and lazy streams of permutations, combinations and partitions. It is written for people solving [Project Euler](https://projecteuler.net/) problems in Go; most of it is general integer arithmetic that works outside Project Euler too. Functions are generic over Go's integer types.

```
go get github.com/t1sk3/eulerlib/v4
```

It requires Go 1.27 or later.

## Quick start

```go
fmt.Println(primes.IsPrime(uint64(18446744073709551557))) // the largest 64-bit prime
fmt.Println(numtheory.Factorize(int64(360)))
fmt.Println(primes.Pi(int64(10_000_000_000))) // primes below 10^10, without enumerating them
fmt.Println(primes.All[int]().Filter(digits.IsPalindrome[int]).Limit(8).ToSlice())
// Output:
// true
// map[2:3 3:2 5:1]
// 455052511
// [2 3 5 7 11 101 131 151]
```

The imports are `github.com/t1sk3/eulerlib/v4/{digits,numtheory,primes}`. Every package has runnable examples on [pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4).

## Packages

| Package | Covers |
|---|---|
| [`primes`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/primes) | Primality (deterministic Miller–Rabin), bitset sieve, segmented-sieve prime streams, smallest-factor table, prime counting and summing without enumeration |
| [`numtheory`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/numtheory) | Divisors and divisor sums, factorization (Pollard's rho), gcd/lcm, modular arithmetic, powers and roots, totient/Möbius, multiplicative order, modular square roots, continued fractions, Pell's equation, predicate builders, collectors |
| [`combinatorics`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/combinatorics) | Factorials, binomials (also mod p), Catalan/Stirling/Bell numbers, partitions, coin-change counts, lazy permutations, combinations, subsets and Cartesian products |
| [`digits`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/digits) | Digit slices and sums, reversal, rotations, digit permutations, palindromes, pandigital checks, concatenation, base conversion |
| [`fibonacci`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/fibonacci) | Fibonacci streams and n-th terms, including `big.Int` by fast doubling |
| [`figurate`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/figurate) | Triangular, square, pentagonal, hexagonal and s-gonal numbers, exact tests, streams |
| [`sequences`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/sequences) | Collatz sequences, Farey sequences, happy numbers, digit chains, linear recurrences mod m |
| [`pythagoras`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/pythagoras) | Pythagorean triplets and triplet streams by Euclid's formula |
| [`paths`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/paths) | Best path sums through triangles and grids |
| [`roman`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/roman) | Roman numerals |
| [`geometry`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/geometry) | Colinearity and quadrants of 2D points, axial hex-grid coordinates |
| [`memo`](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4/memo) | Memoization of functions of one to three arguments, including a goroutine-safe one |

[docs/reference.md](docs/reference.md) lists every function in one line each.

Tools for working on a problem, such as progress bars, a stopwatch and scatter plots of intermediate results, are in the separate [workbench](workbench/README.md) module, `github.com/t1sk3/eulerlib/workbench`. The `plot`, `progress` and `stopwatch` packages in eulerlib v4 are deprecated wrappers around it.

## Working with streams

Open-ended sequences are [go-utils](https://pkg.go.dev/github.com/t1sk3/go-utils/stream) `stream.Stream[E]` values. A stream is lazy, starts over each time it is consumed, and stops at the largest value of its element type instead of overflowing. Bound it with `Limit` or `TakeWhile`:

```go
fmt.Println(primes.All[int]().TakeWhile(stream.LessThan(30)).ToSlice())
fmt.Println(fibonacci.All[uint8]().FindLast().Get()) // the largest that fits
```

Results with a key and a value, such as a factorization, are `iter.Seq2`s. You can range over them or collect them into a map:

```go
for p, e := range numtheory.Factors(360) {
	fmt.Println(p, e) // prime, exponent
}
fmt.Println(maps.Collect(numtheory.Factors(360)))
```

Common reductions are collectors, and predicates are plain `func(E) bool` values, so they also work with `slices.IndexFunc` and similar functions:

```go
fmt.Println(stream.RangeClosed(1, 10).Collect(numtheory.LcmOf[int]()))
fmt.Println(stream.Sum(stream.Range(1, 10).Filter(numtheory.DivisibleByAny(3, 5))))
```

Enumerations such as `Permutations` never modify their input. They yield a new slice per element, which you may keep, and they compute only as far as you read:

```go
for p := range combinatorics.Permutations([]int{1, 2, 3}).All() {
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
- **Predicates and `Optional` results.** `primes.IsPrime`, `numtheory.IsSquare`, the `figurate.Is*` tests, `IsAbundant`, `IsDeficient`, `IsPerfect`, `IsAmicable`, `pythagoras.IsTriplet`, `geometry.AreColinear`, `ModInverse`, `CRT`, `MultiplicativeOrder` and `ModSqrt` never give a wrong answer because an intermediate value overflowed. They use 128-bit arithmetic, or math/big where needed.
- **Factorization.** `Factors`, `Factorize`, `Divisors`, `CountDivisors` and `Totient` are fast for every 64-bit value.
- **Modular arithmetic and roots.** `MulMod` and `PowMod` are exact for any modulus that fits in the type, and so are `Isqrt` and `Iroot`.
- **Prime counts.** `primes.Pi`, and `primes.SumUpTo`, which returns a `*big.Int`.

There are two documented exceptions. `IsAmicable` reports false when the partner is 2^64 or more. `Gcd`, `ExtGcd` and `Abs` return the minimum of a signed type unchanged when the true result, 2^(bits-1), does not fit.

**Wraps silently.** Functions that build a number larger than their arguments wrap, as ordinary Go arithmetic does. Examples are `numtheory.Pow`, `Lcm` and `SquareOfSum`, `combinatorics.Factorial`, the `figurate.Nth*` functions, `digits.FromDigits`, `Reverse`, `Concat`, `Rotations` and `PowerSum`, `primes.Sum`, and the `numtheory.Product` collector. `SumDivisors` and `SumOfSquares` are correct whenever their result fits. When a result may not fit, use a wider type or the `*Big` variant: `FactorialBig`, `PowBig`, `fibonacci.NthBig`, `digits.SumBigInt`.

**Panics.** Programmer errors panic, and each doc comment lists its panics. Examples are a zero or negative modulus, a negative exponent, a base out of range, a negative sieve limit, and a non-prime modulus for `ModSqrt`. A few functions also panic where wrapping would return a wrong value with no way to tell: `primes.NextPrime`, `primes.Nth` and `fibonacci.Nth` when the result does not fit in the type, `sequences.Collatz` when the next term would overflow, and `combinatorics.PermutationCount` beyond `int`.

**Streams stop** at the largest value of their element type instead of overflowing: `primes.All`, `fibonacci.All`, the `figurate` streams.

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

eulerlib follows [semantic versioning](https://semver.org/). Within v4, exported functions keep their signatures; a breaking change would be released as v5 with a new import path. A corrected wrong result is a bug fix, and is listed in [CHANGELOG.md](CHANGELOG.md).

**Why it is already at v4.** eulerlib's early releases were tagged before the project followed the rules Go modules use for versions. Some v1 tags were not complete version numbers. Two v2 tags had the wrong module path, and the v2 patch releases were tagged out of order. v3 and v4 came 11 days apart while the API settled. The major version number is therefore higher than the amount of change behind it. Since v4, every release follows the checklist in [CONTRIBUTING.md](CONTRIBUTING.md), and CI rejects incompatible API changes, so v4 is meant to last. [CHANGELOG.md](CHANGELOG.md#before-v300) has the details.

The public API uses types from [github.com/t1sk3/go-utils](https://github.com/t1sk3/go-utils): `stream.Stream`, `optional.Optional`, `pair.Pair`, `vector.Vec2`/`Vec3`, and the type constraints. go-utils is at v0, and under semantic versioning a v0 module may change incompatibly in any release. What that means for you:

- eulerlib requires go-utils v0.6.1. If your module requires a newer go-utils, Go uses that version for eulerlib too. If that release changed something eulerlib uses, eulerlib stops compiling until eulerlib is updated.
- The methods you call on a returned `Stream` or `Optional` belong to go-utils. When eulerlib moves to a newer go-utils, those methods can change even though eulerlib's own signatures stay the same. This happened in v3.1.0, where go-utils v0.6 turned `stream.Map` and similar functions into methods. The changelog lists every go-utils upgrade.

The module also requires the [workbench](workbench/README.md) module for its deprecated `plot`, `progress` and `stopwatch` wrappers, and through it [progressbar](https://github.com/schollz/progressbar) and [go-echarts](https://github.com/go-echarts/go-echarts). v5 would drop these requirements together with the wrappers.

## Project Euler spoilers

Some functions do most of the work of a specific Project Euler problem, and their doc comments name it (for example "Project Euler #14"). [docs/reference.md](docs/reference.md) does the same. [`example_euler_test.go`](example_euler_test.go) contains complete solutions with their answers. If you want to solve the problems yourself, skip that file and the problem numbers.

## More documentation

- [docs/reference.md](docs/reference.md): every function, by package
- [docs/upgrading.md](docs/upgrading.md): upgrading from v3
- [docs/performance.md](docs/performance.md): benchmarks
- [CHANGELOG.md](CHANGELOG.md)
- [CONTRIBUTING.md](CONTRIBUTING.md)

## License

[MIT](LICENSE)
