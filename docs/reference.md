# eulerlib reference

Every exported function, by package, in one line each. The doc comments on [pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/eulerlib/v4) are the full reference: they state each function's edge cases, panics and overflow behaviour, and most packages have runnable examples. For what is exact and what wraps, see [Overflow and exactness](../readme.md#overflow-and-exactness) in the readme.

## Primes — `primes`

| Function | Description |
|---|---|
| `IsPrime(n)` | Deterministic Miller–Rabin: exact for every value of every integer type |
| `NextPrime(n)` / `PrevPrime(n)` | Smallest prime > n (panics if it doesn't fit in E) / largest prime < n as `Optional` |
| `All[E]()`, `From(n)`, `Between(lo, hi)` | Streams of primes (segmented sieve; Miller–Rabin above 2^48) |
| `UpTo(n)`, `First[E](n)` | Primes ≤ n / the first n primes, as slices |
| `Count(lo, hi)`, `Sum(lo, hi)` | Count / sum of primes in `[lo, hi]` |
| `NewSieve(limit)` → `*Sieve[E]` | Bitset sieve with `Has`, `IsPrime` (usable as a predicate), `Count`, `All`, `Stream`, `Limit` |
| `SmallestFactorSieve(n)` | `spf[i]` = smallest prime factor of i, for `numtheory.FactorizeSPF` |
| `Pi(n)`, `SumUpTo(n)` | Count / sum (`*big.Int`) of the primes ≤ n without enumerating them: O(n^¾) time, O(√n) memory |
| `Nth[E](n)` | The n-th prime, `Nth(1)` = 2 (Euler #7) |
| `IsPrimeBig(n)` | Primality of a `*big.Int`: exact below 2^64, probabilistic (Baillie–PSW plus 20 Miller–Rabin rounds) above |
| `IsCircular(n)`, `IsTruncatable(n)`, `IsLeftTruncatable`, `IsRightTruncatable` | Every rotation / truncation is prime (Euler #35, #37); exact for every value of E |

## Number theory — `numtheory`

| Function | Description |
|---|---|
| `Divisors(n)`, `CountDivisors(n)`, `SumDivisors(n)` | Ascending divisors / their count / sum of proper divisors |
| `SigmaSieve(n)` | `SumDivisors(i)` for every i ≤ n in O(n log n) |
| `IsAbundant`, `IsDeficient`, `IsPerfect`, `IsAmicable` | Divisor-sum predicates, exact even when the sum does not fit in E (`IsAmicable` is false for a partner ≥ 2^64) |
| `AmicablePairs(limit)` | Stream of amicable pairs with both members < limit |
| `Factors(n)` | `iter.Seq2[prime, exponent]`, ascending; fast for every 64-bit n |
| `Factorize(n)`, `FactorizeSPF(n, spf)`, `FactorsSPF` | Factorization as `map[E]int` / using a smallest-factor table |
| `PrimeFactors(n)`, `DistinctPrimeFactors(n)` | With and without repeats, ascending |
| `FactorizeBig(n)` | `[]pair.Pair[*big.Int, int]` |
| `Gcd(...)`, `Lcm(...)`, `IsCoprime`, `ExtGcd` | Never negative, except a gcd of 2^(bits-1), which a signed E cannot hold; `Gcd()` = 0, `Lcm()` = 1 |
| `ModInverse(a, m)`, `CRT(rs, ms)` | Return `optional.Optional`; `CRT` is empty if lcm(moduli) does not fit in E |
| `PowMod(x, y, m)`, `MulMod(a, b, m)` | Exact for any modulus (128-bit intermediate products) |
| `Pow`, `PowBig`, `PowBigFloat`, `IsPowerOfTwo`, `IsSquare`, `Isqrt`, `FloatIsInteger` | Powers and roots; `IsSquare`/`Isqrt` are exact |
| `Totient`, `TotientSieve`, `MobiusSieve`, `DivisorCountSieve` | φ(n), φ(0..n), μ(0..n), d(0..n) |
| `Iroot(n, k)`, `PerfectPower(n)` | Exact integer k-th root / n as base^exp with the largest exp |
| `SumOfTwoSquares(n)` | `(a, b)` with a² + b² = n, as `Optional` |
| `MultiplicativeOrder(a, m)`, `RecurringCycleLength(d)` | Order of a mod m as `Optional` / cycle length of 1/d in decimal (Euler #26) |
| `Jacobi(a, n)`, `ModSqrt(a, p)`, `PrimitiveRoot(p)` | Jacobi/Legendre symbol, Tonelli–Shanks square root as `Optional`, smallest primitive root |
| `SqrtContinuedFraction(n)`, `SqrtCFTerms(n)`, `ECFTerms()` | Continued fraction of √n as `(a0, period)` / as an endless `iter.Seq` / of e (Euler #64, #65) |
| `Convergents(terms)` | `iter.Seq2` of numerator and denominator (`*big.Int`) for any term sequence (Euler #57, #65) |
| `Pell(d)` | Fundamental solution of x² − d·y² = 1 as `Optional` (Euler #66) |
| `Abs`, `SumOfSquares`, `SquareOfSum`, `ToRadians` | Small helpers |
| `DivisibleBy(k)`, `DivisibleByAny(ks...)`, `CoprimeTo(k)` | Predicate builders for `Filter` |
| `Product[E]()`, `GcdOf[E]()`, `LcmOf[E]()` | Collectors for `Collect` |

## Combinatorics — `combinatorics`

| Function | Description |
|---|---|
| `Factorial`, `FactorialBig`, `Binomial` (big), `Partition`, `PartitionTable` | Counting |
| `Catalan(n)`, `Derangements(n)`, `Bell(n)`, `Stirling1(n, k)`, `Stirling2(n, k)` | Counting sequences, as `*big.Int` |
| `WaysToSum(target, parts)` | Coin-change count: ways to write target as a sum of the parts (Euler #31, #76, #77) |
| `BinomialMod(n, k, p)`, `FactorialsMod(n, p)` | C(n, k) mod a prime (Lucas) / tables of i! and its inverse mod p |
| `PermutationCount(items)` | Distinct orderings of a multiset |
| `DigitFactorialSum(n)` | Sum of the factorials of n's digits (Euler #34) |
| `Permutations(items)` | Stream, Heap's algorithm |
| `LexPermutations(items)` | Stream, lexicographic, skips duplicates |
| `NthPermutation(items, k)` | k-th lexicographic permutation without generating the others (Euler #24) |
| `Combinations(items, k)`, `Subsets(items)`, `CartesianProduct(sets...)` | Streams; no size limit |
| `KPermutations(items, k)`, `CombinationsWithReplacement(items, k)` | Streams of ordered k-selections / k-multisets |
| `Partitions(n)` | Stream of the integer partitions of n, parts descending |

## Digits — `digits`

| Function | Description |
|---|---|
| `Of(n)`, `OfBase(n, b)`, `FromDigits(ds)` | Digit slices, most significant first |
| `OfBigInt(n)` | Decimal digits of a `*big.Int`, most significant first |
| `Sum(n)`, `Count(n)`, `SumOf[E]()` | Digit sum / digit count / collector of digit sums |
| `SumString(s)`, `SumDigitString(s)`, `SumBigInt(n)` | Digit sum of a string, skipping other characters / of a string of digits only (faster) / of a `*big.Int` |
| `Reverse(n)` | 1230 → 321 |
| `Rotations(n)` | 197 → [197 971 719] (Euler #35); a rotation that does not fit in E wraps |
| `Signature(n)`, `IsPermutation(a, b)` | Digit counts as a comparable map key / same digits in another order (Euler #49, #52, #62) |
| `PowerSum(n, k)` | Sum of the k-th powers of the digits (Euler #30) |
| `LookAndSay(s)`, `ChampernowneDigit(n)` | Next look-and-say term / n-th digit of 0.123456789101112… (Euler #40) |
| `IsPalindrome(n)`, `IsPalindromeInBase(n, b)`, `IsPalindromeString(s)` | Palindromes (Euler #4, #36) |
| `IsPandigital(n)`, `IsPandigitalN(n, k)` | Digits 1..9 / 1..k each exactly once |
| `IsPandigitalInBase(n, b)`, `IsPandigitalString(s, b)` | Every digit 0..b-1 at least once |
| `Concat(ns...)`, `ConcatString(ns...)` | `Concat(1, 23, 4)` = 1234 |
| `ToBase(n, b)` | Bases 2..62 (`0-9A-Za-z`) |

## Sequences — `fibonacci`, `figurate`, `sequences`, `pythagoras`

| Function | Description |
|---|---|
| `fibonacci.All[E]()`, `AllBig()`, `First`, `Nth`, `NthBig`, `IndexOfFirstWithDigits` | F(0) = 0, F(1) = 1; `NthBig` uses fast doubling |
| `figurate.NthTriangular`, `NthSquare`, `NthPentagonal`, `NthHexagonal`, `NthPolygonal(s, n)` | n-th figurate numbers |
| `figurate.IsTriangular`, `IsPentagonal`, `IsHexagonal`, `IsPolygonal(s, n)` | Exact for every value of E |
| `figurate.PolygonalIndex(s, n)` | The k with P(s, k) = n, as `Optional` |
| `figurate.Triangulars`, `Squares`, `Pentagonals`, `Hexagonals`, `Polygonals(s)` | Streams starting at n = 1 |
| `sequences.Collatz(n)`, `CollatzLength(n)`, `CollatzLengths(limit)`, `LongestCollatz(limit)` | Collatz (Euler #14) |
| `sequences.Farey(n)` | Stream of the reduced fractions in [0, 1] with denominator ≤ n, ascending (Euler #71–73) |
| `sequences.IsHappy(n)`, `ChainLength(start, next)` | Happy numbers / distinct terms before a chain repeats (Euler #74, #92) |
| `sequences.LinearRecurrenceMod(coeffs, initial, n, m)` | n-th term of a linear recurrence mod m by matrix exponentiation |
| `pythagoras.Triplet{A, B, C}` | A triplet with A < B < C; `Perimeter()`, `Scale(k)`; comparable |
| `pythagoras.IsTriplet(a, b, c)` | a² + b² = c², exact for every value of E; checks only the equation, not order or sign |
| `pythagoras.PrimitiveTriplets(maxC)`, `TripletsWithPerimeterAtMost(p)` | Streams via Euclid's formula (Euler #9, #39, #75) |

## Paths and numerals — `paths`, `roman`

| Function | Description |
|---|---|
| `paths.TriangleMax(tri)` | Largest top-to-bottom path sum in a triangle (Euler #18, #67) |
| `paths.GridMinTwoWays(g)` | Smallest path sum, top-left to bottom-right, moving right and down (Euler #81) |
| `paths.GridMinThreeWays(g)` | Left column to right column, moving up, down and right (Euler #82) |
| `paths.GridMinFourWays(g)` | Top-left to bottom-right, moving in all four directions, Dijkstra (Euler #83) |
| `roman.Format(n)`, `roman.Parse(s)` | Minimal Roman numeral / value of a numeral, minimal or not (Euler #89) |

## Geometry — `geometry`

Built on [go-utils' `vector`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/vector) (`Vec2`, `Vec3`, `VecN`), which provides all vector arithmetic.

| Function | Description |
|---|---|
| `AreColinear(p1, p2, p3)` | Three `vector.Vec2` points on one line; exact for every signed type |
| `Quadrant(p)`, `SameQuadrant(p1, p2)` | Quadrant 1–4; axes belong to the quadrant they start, the origin is IV |
| `Hex[E]{Q, R}`, `HexOf(q, r)` | Axial hex coordinate: `S`, `Add`, `Sub`, `Scale`, `Distance`, `Neighbors`, `ToVec2`, `String`; comparable, JSON `{"q", "r"}` |
| `HexAreColinear`, `HexSameQuadrant`, `HexRing(center, radius)` | Hex-grid helpers |
| `CartesianToHex`, `HexToCartesian`, `RoundHex` | Conversion for unit pointy-top hexagons |

## Progress bars — `progress`

| Function | Description |
|---|---|
| `Slice(s, opts...)` | `iter.Seq2[int, T]` over a slice |
| `N(n, opts...)` | `iter.Seq[int]` over `[0, n)` |
| `Spinner(opts...)` | Unbounded count with a spinner |
| `Seq(seq, total, opts...)`, `Stream(s, total, opts...)` | Wrap any `iter.Seq` or stream; `total < 0` draws a spinner |
| `WithWidth`, `WithWriter`, `WithLabel` | Options; `Option` is an alias for `progressbar.Option`, so any of those works too |

The bar is created when iteration starts, so a sequence can be ranged over more than once. If the loop ends early, the last frame shows the count reached.

```go
total := primes.Count(2, 2_000_000)
fmt.Println(stream.Sum(progress.Stream(primes.Between(2, 2_000_000), total)))
```

## Timing — `stopwatch`

`Start(label, opts...)` returns a stop func that prints `"<label>: <elapsed>"` and returns the duration; `Time(label, fn, opts...)` times `fn`. The only `Option` is `WithWriter(w)`, which redirects the output.

```go
defer stopwatch.Start("part 2")()
```

## Memoization — `memo`

| Function | Description |
|---|---|
| `Memoize(fn)`, `Memoize2(fn)`, `Memoize3(fn)` | Cache a one-, two- or three-argument function (not goroutine-safe) |
| `MemoizeWithClear(fn)` | `Memoize` plus a function that empties the cache |
| `MemoizeConcurrent(fn)` | Goroutine-safe; `fn` runs without a lock held, so recursion is fine |

```go
var fib func(n int) int64
fib = memo.Memoize(func(n int) int64 {
	if n < 2 {
		return int64(n)
	}
	return fib(n-1) + fib(n-2)
})
```

## Plotting — `plot`

| Function | Description |
|---|---|
| `Scatter2D(points, path, opts...)`, `Scatter3D(...)` | Interactive HTML scatter plots (ECharts via [go-echarts](https://github.com/go-echarts/go-echarts)); returns the HTML and writes it to `path` if non-empty |
| `SaveCSV2D`, `SaveCSV3D` | CSV export |
| `Point2D[E]{X, Y, Label}`, `Point3D[E]{X, Y, Z, Label}` | A point to plot; `Label` is optional |
| `PointFromVec2`, `PointFromVec3`, `PointFromPair`, `Points2D(seq)`, `Points3D(seq)` | Build points from go-utils vectors, pairs and `iter.Seq`s |

Options (type `Option`): `WithTitle`, `WithXLabel`, `WithYLabel`, `WithZLabel`, `WithSize`, `WithPointSize`, `WithColor`, `WithTheme`.

```go
pts := plot.Points2D(stream.RangeClosed(1, 10).
	Map(func(n int) vector.Vec2[int] { return vector.Of2(n, n*n) }).All())
plot.Scatter2D(pts, "squares.html", plot.WithTitle("y = x^2"))
```
