# Changelog

All notable changes to eulerlib are documented here. This project follows [Semantic Versioning](https://semver.org/); because Go modules encode breaking changes in the import path, a major bump also means the module path changes (e.g. `.../v2` → `.../v3`). Dates are those of the tagged commit.

## Unreleased

## v5.0.0 (2026-12-27)

v5: the module path is `github.com/t1sk3/eulerlib/v5`, and the API follows Go conventions more closely: sequences are standard iterators and missing results are `(value, ok)`. [docs/upgrading.md](docs/upgrading.md) says how to move.

### Added

- `roman.ErrSyntax`, which every error from `roman.Parse` wraps.

### Changed

- **Breaking:** functions that returned a `stream.Stream` now return an `iter.Seq`, or an `iter.Seq2` for `numtheory.AmicablePairs` and `sequences.Farey`. Wrap it with go-utils' `stream.FromSeq` or `stream.FromSeq2` to get the stream back.
- **Breaking:** functions that returned an `optional.Optional` now return `(value, ok)`: `primes.PrevPrime`, `numtheory.ModInverse`, `ModSqrt`, `MultiplicativeOrder`, `CRT`, `Pell`, `SumOfTwoSquares` and `figurate.PolygonalIndex`. `CRT`, `Pell` and `SumOfTwoSquares` return their two values separately instead of as a `pair.Pair`.
- **Breaking:** `sequences.LongestCollatz` returns `(start, length)` instead of a `pair.Pair`.
- **Breaking:** `combinatorics.Factorial` and `figurate.NthTriangular`, `NthSquare`, `NthPentagonal`, `NthHexagonal` and `NthPolygonal` panic when the result does not fit in the type, like `primes.Nth` and `fibonacci.Nth`. They used to return a wrapped value, and `Factorial` did not return at all for the largest value of a type, such as `uint8(255)`. The compiler does not report this change.
- **Breaking:** `numtheory.FactorizeBig`, which returned a slice of pairs, is now `FactorsBig`, an `iter.Seq2` like `Factors`.
- **Breaking:** `geometry.Hex.ToVec2` is now `Vec2`.
- **Breaking:** the module path is `github.com/t1sk3/eulerlib/v5`.
- **Breaking:** requires go-utils v0.9.0, which moved its types to new modules. The API uses the constraints from `github.com/t1sk3/go-utils/core`, and `vector.Vec2` and `Vec3` from `github.com/t1sk3/go-utils/geometry`. `stream.Stream` keeps its import path. `Optional.Get` is gone in go-utils v0.9.0; use `OrZero`.
- `memo.MemoizeConcurrent` keeps its cache in a `sync.Map` instead of go-utils' `concurrent.Map`. Its behaviour is unchanged: `fn` runs without a lock held, and when several goroutines compute the same key, the first result stored wins. eulerlib no longer imports go-utils' `concurrent` package.

### Removed

- **Breaking:** `primes.Sieve.Stream`. Use `stream.FromSeq(sv.All())`.
- **Breaking:** the `plot`, `progress` and `stopwatch` packages, deprecated in v4.2.0. Import them from `github.com/t1sk3/eulerlib/workbench/v2` instead. eulerlib no longer requires the workbench, progressbar or go-echarts.

## v4.2.0 (2026-12-24)

`plot`, `progress` and `stopwatch` move to the separate workbench module and are deprecated here. No exported API was removed or changed.

### Deprecated

- `plot`, `progress` and `stopwatch` moved to the new module [`github.com/t1sk3/eulerlib/workbench`](workbench/README.md), released separately as `workbench/v1.0.0`. In eulerlib v4 they are now wrappers around it, with the same API and behaviour, and are deprecated. Import `github.com/t1sk3/eulerlib/workbench/{plot,progress,stopwatch}` in new code. They will be removed in v5.

### Changed

- eulerlib requires `github.com/t1sk3/eulerlib/workbench v1.0.0`, which now provides the progressbar and go-echarts requirements. The selected versions of every other module are unchanged.

### Documentation

- The readme and the changelog explain why the version number is already at v4: the early tags did not follow Go's module versioning rules.

## v4.1.1 (2026-12-24)

Bug fixes, a faster `IsPrime` for 32-bit values, and documentation. No exported API was added or removed. This release also retracts v4.0.1 (see below), so `go get` and `go list -m -u` stop offering it.

### Fixed

- `progress.Slice`, `N`, `Seq` and `Stream` filled the bar to its total when the loop ended early (a `break`, a `return` or a panic in the loop body), and `Seq` did the same for a sequence shorter than `total`: breaking at 10 of 100 ended on `100/100`. The last frame now shows the count reached, and is drawn even when the bar's redraw throttle would have skipped it. A loop that runs to the end still ends on the full count, and the completion newline from `WithWriter` is still written once. `Spinner` already showed the true count.
- `geometry.AreColinear` and `HexAreColinear` computed the cross product in E, so it could wrap to 0: for `int64` they reported (0,0), (2^32,0), (0,2^32) as colinear, and for `int8` (31,-73), (127,92), (63,94). They now compare the two products in 128 bits and are exact for every signed type, including when the coordinate differences themselves overflow E.
- `pythagoras.IsTriplet` squared in E and was true for wrapped values, such as `int32` (65536, 65536, 0) and `int64` (2^32, 2^32, 2^32). It is now exact for every integer type, including negative and minimum values. It still checks only a² + b² = c², so (4, 3, 5), (-3, 4, 5) and (0, 1, 1) are accepted; this is now documented.
- `numtheory.IsAmicable` summed divisors in E, so a partner that did not fit wrapped: `IsAmicable(uint8(220))` was false. Both sums are now exact in uint64 (falling back to math/big). It reports false for the one case it cannot check: a partner of 2^64 or more.
- `primes.IsCircular` built the rotations of 20-digit `uint64` values in 64 bits, where they can wrap. No input is known for which this gave a wrong answer, but it is now exact by construction: rotations are computed in 128 bits and tested with a deterministic Miller–Rabin test. It also no longer allocates.
- Documented that `digits.Rotations` wraps a rotation that does not fit in E (including 20-digit `uint64` values), and that `numtheory.ExtGcd` has the same exception as `Gcd`: for `int8`, `ExtGcd(-128, -128)` returns g = -128.

### Changed

- `primes.IsPrime` (and everything built on it: `NextPrime`, `PrevPrime`, `Sieve.IsPrime` above the sieve, `numtheory.ModSqrt`, ...) uses Miller–Rabin with the bases 2, 7 and 61 and plain 64-bit arithmetic for n < 2^32, instead of 12 bases with 128-bit products. That test is deterministic below 4,759,123,141. Testing every n below 5,000,000 went from 454 ms to 128 ms on an Apple M5; inputs of 2^32 and above are unchanged.

### Documentation

- The readme is now an introduction: what eulerlib is, a quick start, the packages, streams, what is exact and what wraps (replacing the claim that everything is exact over the full 64-bit range), which function to choose with measured times, and what the go-utils v0 dependency means for you. The per-package tables moved to [docs/reference.md](docs/reference.md), which now lists every exported identifier; the v3 to v4 guide moved to [docs/upgrading.md](docs/upgrading.md); benchmarks are in [docs/performance.md](docs/performance.md); and [CONTRIBUTING.md](CONTRIBUTING.md) is new.

## v4.1.0 (2026-11-13)

### Added

- `numtheory`: `MultiplicativeOrder`, `RecurringCycleLength`, `Jacobi`, `ModSqrt` (Tonelli–Shanks), `PrimitiveRoot`, `Iroot`, `PerfectPower`, `SumOfTwoSquares`, `DivisorCountSieve`, `SqrtContinuedFraction`, `SqrtCFTerms`, `ECFTerms`, `Convergents` and `Pell`.
- `primes`: `Pi` and `SumUpTo` count and sum the primes up to n without enumerating them (O(n^¾) time, O(√n) memory); `Nth`, `IsPrimeBig`, `IsCircular`, `IsTruncatable`, `IsLeftTruncatable`, `IsRightTruncatable`.
- `combinatorics`: `Catalan`, `Derangements`, `Bell`, `Stirling1`, `Stirling2`, `WaysToSum`, `BinomialMod` (Lucas), `FactorialsMod`, and the streams `KPermutations`, `CombinationsWithReplacement` and `Partitions`.
- `digits`: `Rotations`, `Signature`, `IsPermutation`, `PowerSum`, `LookAndSay`, `ChampernowneDigit`; and `OfBigInt`, `SumBigInt` and `SumDigitString` (the digits and digit sum of a `*big.Int`, and a faster digit sum for strings known to contain only digits).
- `sequences`: `Farey`, `IsHappy`, `ChainLength`, `LinearRecurrenceMod`.
- `figurate`: `PolygonalIndex`, `IsPolygonal`.
- `memo`: `Memoize3`, `MemoizeWithClear`.
- New package `paths`: `TriangleMax`, `GridMinTwoWays`, `GridMinThreeWays`, `GridMinFourWays`.
- New package `roman`: `Format`, `Parse`.

### Fixed

From a review of v4.0.0.

- `plot.Scatter2D`/`Scatter3D` embedded titles, axis captions, colors and point labels in the page's `<script>` without escaping, so a string containing `</script>` could inject markup. They are now escaped. The package documentation no longer calls the output self-contained: it loads ECharts from go-echarts' asset host.
- `plot.SaveCSV2D`/`SaveCSV3D` ignored an error from closing the file.
- `pythagoras.PrimitiveTriplets` and `TripletsWithPerimeterAtMost` overflowed their bound checks for narrow element types and yielded invalid triplets (for `int32`, from a bound of about 2^30 and 2^29 respectively).
- `numtheory.SumOfSquares` overflowed an intermediate product, so it was wrong for results that fit (for `int64`, from n ≈ 1.66 million). It now returns 0 for n <= 0.
- `numtheory.IsAbundant`, `IsDeficient` and `IsPerfect` were wrong when the divisor sum did not fit in the element type, and `IsAbundant` was true for negative numbers.
- `numtheory.CRT` returned a wrapped modulus when lcm(moduli) did not fit in the element type; it now returns an empty Optional.
- `combinatorics.Binomial` returned 0 for a `uint64` n above `MaxInt64`.
- `numtheory.Gcd` documents its one negative result (a gcd of 2^(bits-1) in a signed type).

## v4.0.1 (2026-11-13), retracted

v4.0.1 was tagged on the merge commit of the v4.1.0 changes, so its files are identical to v4.1.0: despite the patch number, it contains every v4.1.0 addition and fix. It is retracted in v4.1.1; use v4.1.0 or later, which has the same code.

## v4.0.0 (2026-11-10)

The migration table, with code, is in [docs/upgrading.md](docs/upgrading.md).

### Breaking

- The module path is now `github.com/t1sk3/eulerlib/v4`.
- Packages renamed to Go style: `prime_numbers` → `primes`, `num_theory` → `numtheory` (combinatorics moved to the new `combinatorics` package, digit helpers to `digits`).
- Removed `etc` (its Euler-specific parts moved to `digits` and `numtheory`; the rest is covered by go-utils `stream`, `slices` and builtins), `utils` (obsolete reflection checks) and `vector` (use go-utils `types/vector`; coordinate helpers moved to `geometry`). Complex-valued vectors are no longer supported.
- Lazy and infinite sequences are `stream.Stream[E]`; key/value results are `iter.Seq2`. Removed every channel-returning function (`PrimeGenerator`, `GenFibo`, `GenFiboBig`) and `PrimeNumberIterator`.
- Factorizations use `int` exponents: `Factorize` returns `map[E]int`; `FactorizeBigInt` and `PrimeFactorsBigInt` became one `FactorizeBig` returning `[]pair.Pair[*big.Int, int]`.
- `PowMod` returns `E` instead of `int64`; `Pow` takes an `int` exponent; `CountDivisors` and `digits.Count` return `int`.
- `Permutations`/`Combinations` are lazy streams that never modify their input; `Combinations(set, 0)` no longer means "all sizes" (use `Subsets`).
- Fibonacci numbers start at F(0) = 0 everywhere (`GenFibo` started at 1, 2, 3).
- `progress.ProgressBar` → `progress.Slice`, `progress.ProgressBarN` → `progress.N`.
- `vector.HexCoordinate` (pointer, embedding `Vector2`) → `geometry.Hex[E]{Q, R}`, a comparable value type.
- Behaviour changes: `digits.IsPandigital` requires digits 1–9 **exactly once** (v3's `etc.IsPandigital` only checked presence); `figurate.IsPentagonal(0)` and `IsHexagonal(0)` are now true, like `IsTriangular(0)`; `AmicablePairs(limit)` requires both members below `limit`; `Gcd()` returns 0 and `Lcm()` returns 1 instead of panicking; `digits.ToBase` panics on a base outside 2..62 instead of returning `""`; `sequences.Collatz` panics instead of silently overflowing E; `FloatIsInteger(±Inf)` is false.

### Added

- `primes`: `PrevPrime`, `Sieve` (bitset, with `Has`, `IsPrime`, `Count`, `All`, `Stream`), `All`/`From`/`Between` streams backed by a segmented sieve, `UpTo`, `First`, `Count`, `Sum`.
- `numtheory`: `Factors` (`iter.Seq2`), `FactorsSPF`, `DistinctPrimeFactors`, `SigmaSieve`, `MulMod`, `Isqrt`, predicate builders `DivisibleBy`, `DivisibleByAny`, `CoprimeTo`, collectors `Product`, `GcdOf`, `LcmOf`.
- `combinatorics`: `LexPermutations`, `NthPermutation`, `Subsets`, `CartesianProduct`, `PartitionTable`.
- `digits`: `OfBase`, `FromDigits`, `Reverse`, `IsPalindromeInBase`, `IsPandigitalN`, `Concat`, `ConcatString`, `SumOf` collector.
- `fibonacci.IndexOfFirstWithDigits`; `figurate.NthSquare`, `NthPolygonal` and streams for every kind; `sequences.CollatzLengths`; `pythagoras.Triplet`, `PrimitiveTriplets`, `TripletsWithPerimeterAtMost`; `geometry.HexRing`, `Hex.Distance`, `Hex.Neighbors`; `memo.MemoizeConcurrent`; `progress.Seq`, `progress.Stream`; `plot.PointFromVec2/Vec3/Pair`, `Points2D`, `Points3D`.
- Runnable `Example` tests in every package, and `example_euler_test.go` solving Euler #1, #5, #7, #10, #14, #21, #24 and #45, each checked against a brute-force solution.

### Changed

- `IsPrime` is a deterministic Miller–Rabin test, exact for all 64-bit values.
- `Factors`, `Factorize`, `Divisors`, `CountDivisors`, `SumDivisors` and `Totient` factorize with trial division plus Pollard's rho, so they are fast for every 64-bit input.
- `Divisors` is sorted ascending.
- `NthBig` (was `FibonacciSingleBig`) uses fast doubling.
- `LongestCollatz` uses a memoised length table.
- `CRT` combines congruences with overflow-free modular multiplication.

### Fixed

- `IsPrime`, `IsSquare` and `figurate.Is*` used `math.Sqrt` on float64 (exact only up to 2^53), and `figurate.Is*` overflowed computing `8n+1`/`24n+1`; all are now exact for every value of their type.
- `PowMod` required `p < 2^31`; it is now exact for any modulus.
- `Combinations` used a bitmask and broke for 64 or more elements.
- `Permutations` modified the caller's slice.
- `PrimeCount` was O(n√n) and `Primes`/`NextPrime` used trial division per candidate; the segmented sieve makes the first million primes ~260× faster (5.1 s → 19.5 ms).
- The channel generators leaked a goroutine when the caller stopped early.
- `etc.DecimalToBase` was wrong for `MinInt64` and for `uint64` values above `MaxInt64`; `digits.ToBase` is exact.
- `etc.IsPandigitalInBaseString` could not read letter digits (bases above 10).
- `CRT` could overflow for moduli whose product is close to `MaxInt64`.
- `num_theory.AmicablePairsBelow` could return pairs whose larger member was not below the limit.

## v3.1.0 (2026-11-10)

No exported signatures change in this release.

### Changed

- The minimum Go version is now **1.27** (`go 1.27.0` in `go.mod`). Go 1.24 no longer receives security fixes, and CI already only ran on 1.27, so the old minimum was never tested.
- go-utils is upgraded from v0.1.0 to **v0.6.1**. The separate `github.com/t1sk3/go-utils/types` module is no longer required: since go-utils v0.5.1 those packages live in the root module, and requiring both caused "ambiguous import" errors for projects that also depend on a recent go-utils. If your own `go.mod` still lists it, run `go get github.com/t1sk3/go-utils/types@none`.
- go-utils v0.6.1 removed its package-level `stream.Map`/`stream.Fold`/... functions in favour of generic methods, so eulerlib's internal calls now use the method form (`s.Map(f)`, `s.Fold(init, f)`). No behaviour change.
- Dependency refresh: `go-echarts` v2.7.3, `schollz/progressbar` v3.19.1, `golang.org/x/sys` v0.50.0, `golang.org/x/term` v0.48.0.
- `etc.Sort` uses `slices.SortFunc` instead of `sort.Slice` (still not stable).
- Mechanical modernisations from `go fix` (`any`, `reflect.TypeFor`, `range n`, `strings.Builder`).
- CI: `actions/setup-go@v5`, Go version taken from `go.mod` plus a `stable` job; checks `gofmt`, `go mod tidy -diff`, `go vet`, `go fix -diff`, and runs tests with `-race`.

### Fixed

- `prime_numbers.Primes()` was not reusable: the stream shared one iterator, so consuming it a second time continued where the first left off (`[2 3 5]`, then `[7 11 13]`). Each consumption now starts again at 2.
- `num_theory.Factorize` looped up to `n` instead of `sqrt(n)`, so factorizing a large prime took O(n) steps (seconds for 10^9+7). It now stops at `sqrt(n)` (written as `i <= n/i` so it can't overflow) and is cross-checked against the old implementation for every n in [0, 5000].
- `progress.ProgressBar`, `ProgressBarN` and `Spinner` created (and drew) their bar when the function was called rather than when iteration started, and ranging over the returned sequence twice reused an already finished bar. The bar is now created inside the sequence, so nothing is drawn before the loop starts and every loop gets a fresh bar.

## v3.0.0 (2026-10-30)

### Breaking

- The module path changed from `github.com/t1sk3/eulerlib/v2` to `github.com/t1sk3/eulerlib/v3`. Update every import accordingly.
- `utils.Integer`, `utils.RealNumber`, `utils.Comparable`, `utils.SignedInteger`, `utils.UnsignedInteger`, `utils.Float`, `utils.Complex`, `utils.Number`, and `utils.SignedNumber` were removed. Every exported function that was constrained by one of them now uses the equivalent type from [`github.com/t1sk3/go-utils/types/constraints`](https://github.com/t1sk3/go-utils) — see the migration table in [the v3.0.0 readme](https://github.com/t1sk3/eulerlib/blob/v3.0.0/readme.md#type-constraints-and-upgrading-from-v2). Calling eulerlib's functions with concrete types (`int`, `int64`, `float64`, ...) is unaffected; only code that referenced eulerlib's constraint types directly needs updating.
- `num_theory.ModInverse(a, m)` now returns `optional.Optional[E]` instead of `(E, bool)`.
- `num_theory.CRT(remainders, moduli)` now returns `optional.Optional[pair.Pair[E, E]]` (the pair is `(x, M)`) instead of `(E, E, bool)`.
- `utils`'s reflection-based type checks (`SameType`, `IsInteger`, ...) are unchanged and remain in the `utils` package.

### Added

- `prime_numbers.Primes[E]()` — an infinite, lazily-computed `stream.Stream[E]` of primes, composable with `.Limit()`, `.TakeWhile()`, `.Filter()`, etc. without an upper bound up front.
- `etc.FirstMatching(start, step, predicate)` — generic "find the first n such that..." search, returning `optional.Optional[E]`.
- `sequences.LongestCollatz(limit)` — the starting number under `limit` with the longest Collatz chain (Project Euler #14), as `pair.Pair[E, int]`.
- `num_theory.AmicablePairsBelow(limit)` — every amicable pair under `limit` (Project Euler #21), as `[]pair.Pair[E, E]`.
- `etc.MostFrequent(slice)` — the most common element and its count, as `optional.Optional[pair.Pair[E, int]]`.

### Changed

- eulerlib now depends on [`github.com/t1sk3/go-utils`](https://github.com/t1sk3/go-utils) for generic constraints, `Optional`, `Pair`, `Set`, and `Stream`.
- `go.mod`'s `go` directive moved from `1.23` to `1.24.8` (required by go-utils).
- `memo.Memoize2` uses `pair.Pair` as its cache key instead of a private struct.
- `etc.Unique`/`etc.RemoveDuplicates` use `set.Set` for membership tracking; `etc.Sum` delegates to `stream.Fold`.
- `prime_numbers.FirstNPrimes` is implemented with `stream.Generate(...).Limit(n).ToSlice()`.

## Before v3.0.0

These releases predate this changelog; their changes are in the [git history](https://github.com/t1sk3/eulerlib/commits/main) and [tags](https://github.com/t1sk3/eulerlib/tags). They were tagged before the project followed the rules Go modules use for versions, which is why eulerlib reached v4 quickly:

- **v1.** The first tags, `v1`, `v1.1` and `v1.2`, are not complete semantic versions, so the go command ignores them. The first v1 version it can install is v1.2.1.
- **v2.** From v2 on, Go requires the major version in the module path (`github.com/t1sk3/eulerlib/v2`). v2.0.0 and v2.1.0 were tagged with the path `github.com/t1sk3/eulerlib` instead, and `go get` refuses v2.1.0. The path was corrected in v2.0.1, which was tagged after v2.1.0, so the v2 patch versions do not follow the order the changes were made in. v2.0.9 and v2.1.1 are the same commit.
- **v3 and v4.** v3.0.0 (2026-10-30) was the first major version with the correct path from the start, and v4.0.0 followed 11 days later with the package renames listed above.

Since v4, releases follow the checklist in [CONTRIBUTING.md](CONTRIBUTING.md#releasing), CI checks API compatibility on every pull request, and the changelog covers every release.
