# eulerlib reference

Every exported function, by package, in one line each. The doc comments on [pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/eulerlib/v5) are the full reference: they state each function's edge cases, panics and overflow behaviour, and most packages have runnable examples. For what is exact and what wraps, see [Overflow and exactness](../readme.md#overflow-and-exactness) in the readme.

## Primes — `primes`

| Function | Description |
|---|---|
| `IsPrime(n)` | Deterministic Miller–Rabin: exact for every value of every integer type |
| `NextPrime(n)` / `PrevPrime(n)` | Smallest prime > n (panics if it doesn't fit in E) / largest prime < n as `(p, ok)` |
| `All[E]()`, `From(n)`, `Between(lo, hi)` | `iter.Seq` of primes (segmented sieve; Miller–Rabin above 2^48) |
| `AllStream[E]()`, `FromStream(n)`, `BetweenStream(lo, hi)` | The same as go-utils streams |
| `UpTo(n)`, `First[E](n)` | Primes ≤ n / the first n primes, as slices |
| `Count(lo, hi)`, `Sum(lo, hi)` | Count / sum of primes in `[lo, hi]` |
| `NewSieve(limit)` → `*Sieve[E]` | Bitset sieve with `Has`, `IsPrime` (usable as a predicate), `Count`, `All`, `AllStream`, `Limit` |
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
| `AmicablePairs(limit)`, `AmicablePairsStream` | `iter.Seq2` / stream of `pair.Pair` of the amicable pairs with both members < limit |
| `Factors(n)` | `iter.Seq2[prime, exponent]`, ascending; fast for every 64-bit n |
| `Factorize(n)`, `FactorizeSPF(n, spf)`, `FactorsSPF` | Factorization as `map[E]int` / using a smallest-factor table |
| `PrimeFactors(n)`, `DistinctPrimeFactors(n)` | With and without repeats, ascending |
| `FactorsBig(n)` | `Factors` for a `*big.Int`: `iter.Seq2[*big.Int, int]` |
| `Gcd(...)`, `Lcm(...)`, `IsCoprime`, `ExtGcd` | Never negative, except a gcd of 2^(bits-1), which a signed E cannot hold; `Gcd()` = 0, `Lcm()` = 1 |
| `ModInverse(a, m)`, `CRT(rs, ms)` | Return `(x, ok)` and `(x, m, ok)`; `ok` is false for `CRT` if lcm(moduli) does not fit in E |
| `PowMod(x, y, m)`, `MulMod(a, b, m)` | Exact for any modulus (128-bit intermediate products) |
| `Pow`, `PowBig`, `PowBigFloat`, `IsPowerOfTwo`, `IsSquare`, `Isqrt`, `FloatIsInteger` | Powers and roots; `IsSquare`/`Isqrt` are exact |
| `Totient`, `TotientSieve`, `MobiusSieve`, `DivisorCountSieve` | φ(n), φ(0..n), μ(0..n), d(0..n) |
| `Iroot(n, k)`, `PerfectPower(n)` | Exact integer k-th root / n as base^exp with the largest exp |
| `SumOfTwoSquares(n)` | `(a, b, ok)` with a² + b² = n |
| `MultiplicativeOrder(a, m)`, `RecurringCycleLength(d)` | Order of a mod m as `(k, ok)` / cycle length of 1/d in decimal (Euler #26) |
| `Jacobi(a, n)`, `ModSqrt(a, p)`, `PrimitiveRoot(p)` | Jacobi/Legendre symbol, Tonelli–Shanks square root as `(x, ok)`, smallest primitive root |
| `SqrtContinuedFraction(n)`, `SqrtCFTerms(n)`, `ECFTerms()` | Continued fraction of √n as `(a0, period)` / as an endless `iter.Seq` / of e (Euler #64, #65) |
| `Convergents(terms)` | `iter.Seq2` of numerator and denominator (`*big.Int`) for any term sequence (Euler #57, #65) |
| `Pell(d)` | Fundamental solution of x² − d·y² = 1 as `(x, y, ok)` (Euler #66) |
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
| `Permutations(items)` | `iter.Seq`, Heap's algorithm |
| `LexPermutations(items)` | `iter.Seq`, lexicographic, skips duplicates |
| `NthPermutation(items, k)` | k-th lexicographic permutation without generating the others (Euler #24) |
| `Combinations(items, k)`, `Subsets(items)`, `CartesianProduct(sets...)` | `iter.Seq`; no size limit |
| `KPermutations(items, k)`, `CombinationsWithReplacement(items, k)` | `iter.Seq` of ordered k-selections / k-multisets |
| `Partitions(n)` | `iter.Seq` of the integer partitions of n, parts descending |
| `PermutationsStream`, `LexPermutationsStream`, `CombinationsStream`, `SubsetsStream`, `CartesianProductStream`, `KPermutationsStream`, `CombinationsWithReplacementStream`, `PartitionsStream` | Each of the above as a go-utils stream |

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
| `fibonacci.All[E]()`, `AllBig()`, `First`, `Nth`, `NthBig`, `IndexOfFirstWithDigits` | F(0) = 0, F(1) = 1; `All` and `AllBig` are `iter.Seq`; `NthBig` uses fast doubling |
| `fibonacci.AllStream`, `AllBigStream` | `All` and `AllBig` as go-utils streams |
| `figurate.NthTriangular`, `NthSquare`, `NthPentagonal`, `NthHexagonal`, `NthPolygonal(s, n)` | n-th figurate numbers |
| `figurate.IsTriangular`, `IsPentagonal`, `IsHexagonal`, `IsPolygonal(s, n)` | Exact for every value of E |
| `figurate.PolygonalIndex(s, n)` | The k with P(s, k) = n, as `(k, ok)` |
| `figurate.Triangulars`, `Squares`, `Pentagonals`, `Hexagonals`, `Polygonals(s)` | `iter.Seq` starting at n = 1 |
| `figurate.TriangularsStream`, `SquaresStream`, `PentagonalsStream`, `HexagonalsStream`, `PolygonalsStream` | The same as go-utils streams |
| `sequences.Collatz(n)`, `CollatzStream(n)` | The Collatz sequence as `iter.Seq` / stream |
| `sequences.CollatzLength(n)`, `CollatzLengths(limit)`, `LongestCollatz(limit)` | Collatz lengths; `LongestCollatz` returns `(start, length)` (Euler #14) |
| `sequences.Farey(n)`, `FareyStream(n)` | `iter.Seq2` / stream of `pair.Pair` of the reduced fractions in [0, 1] with denominator ≤ n, ascending (Euler #71–73) |
| `sequences.IsHappy(n)`, `ChainLength(start, next)` | Happy numbers / distinct terms before a chain repeats (Euler #74, #92) |
| `sequences.LinearRecurrenceMod(coeffs, initial, n, m)` | n-th term of a linear recurrence mod m by matrix exponentiation |
| `pythagoras.Triplet{A, B, C}` | A triplet with A < B < C; `Perimeter()`, `Scale(k)`; comparable |
| `pythagoras.IsTriplet(a, b, c)` | a² + b² = c², exact for every value of E; checks only the equation, not order or sign |
| `pythagoras.PrimitiveTriplets(maxC)`, `TripletsWithPerimeterAtMost(p)` | `iter.Seq` via Euclid's formula (Euler #9, #39, #75) |
| `pythagoras.PrimitiveTripletsStream`, `TripletsWithPerimeterAtMostStream` | The same as go-utils streams |

## Paths and numerals — `paths`, `roman`

| Function | Description |
|---|---|
| `paths.TriangleMax(tri)` | Largest top-to-bottom path sum in a triangle (Euler #18, #67) |
| `paths.GridMinTwoWays(g)` | Smallest path sum, top-left to bottom-right, moving right and down (Euler #81) |
| `paths.GridMinThreeWays(g)` | Left column to right column, moving up, down and right (Euler #82) |
| `paths.GridMinFourWays(g)` | Top-left to bottom-right, moving in all four directions, Dijkstra (Euler #83) |
| `roman.Format(n)`, `roman.Parse(s)` | Minimal Roman numeral / value of a numeral, minimal or not; errors wrap `roman.ErrSyntax` (Euler #89) |

## Geometry — `geometry`

Built on [go-utils' `vector`](https://pkg.go.dev/github.com/t1sk3/go-utils/geometry/vector) (`Vec2`, `Vec3`, `VecN`), which provides all vector arithmetic.

| Function | Description |
|---|---|
| `AreColinear(p1, p2, p3)` | Three `vector.Vec2` points on one line; exact for every signed type |
| `Quadrant(p)`, `SameQuadrant(p1, p2)` | Quadrant 1–4; axes belong to the quadrant they start, the origin is IV |
| `Hex[E]{Q, R}`, `HexOf(q, r)` | Axial hex coordinate: `S`, `Add`, `Sub`, `Scale`, `Distance`, `Neighbors`, `Vec2`, `String`; comparable, JSON `{"q", "r"}` |
| `HexAreColinear`, `HexSameQuadrant`, `HexRing(center, radius)`, `HexRingStream` | Hex-grid helpers; `HexRing` is an `iter.Seq` |
| `CartesianToHex`, `HexToCartesian`, `RoundHex` | Conversion for unit pointy-top hexagons |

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

## Workbench — `plot`, `progress`, `stopwatch`

These packages are in the separate [workbench module](../workbench/README.md#reference), `github.com/t1sk3/eulerlib/workbench/v2`, which documents them. eulerlib v4's deprecated wrappers of the same name were removed in v5.
