# Upgrading from v4 to v5

v5 returns standard iterators and `(value, ok)` results where v4 returned go-utils streams and Optionals. It also follows go-utils v0.9.0, which moved the types in eulerlib's API to new modules, and drops the `plot`, `progress` and `stopwatch` wrappers that v4.2.0 deprecated. Computed results are unchanged, except where one did not fit in its type (step 6).

1. Change imports from `github.com/t1sk3/eulerlib/v4/...` to `github.com/t1sk3/eulerlib/v5/...`.
2. Change the go-utils imports that you use with eulerlib:

   | v4 (go-utils v0.6 to v0.8) | v5 (go-utils v0.9.0) |
   |---|---|
   | `github.com/t1sk3/go-utils/stream` | unchanged |
   | `github.com/t1sk3/go-utils/types/optional` | `github.com/t1sk3/go-utils/core/optional` |
   | `github.com/t1sk3/go-utils/types/pair` | `github.com/t1sk3/go-utils/core/pair` |
   | `github.com/t1sk3/go-utils/types/constraints` | `github.com/t1sk3/go-utils/core/constraints` |
   | `github.com/t1sk3/go-utils/types/vector` | `github.com/t1sk3/go-utils/geometry/vector` |

   `Optional.Get` no longer exists; `OrZero` does the same.
3. Replace `github.com/t1sk3/eulerlib/v4/{plot,progress,stopwatch}` with `github.com/t1sk3/eulerlib/workbench/v2/{plot,progress,stopwatch}`. `progress` and `stopwatch` are the same; `plot` changed:

   | v4 | workbench v2 |
   |---|---|
   | `plot.Scatter2D(points, path, opts...)` | `plot.SaveScatter2D(path, points, opts...)`, or `plot.WriteScatter2D(w, points, opts...)`; same for 3D |
   | `plot.SaveCSV2D(points, path)` | `plot.SaveCSV2D(path, points)`; same for 3D |
4. Run `go get github.com/t1sk3/eulerlib/v5` and `go mod tidy`.
5. Fix what no longer compiles:

   | v4 | v5 |
   |---|---|
   | a function returning `stream.Stream`, such as `primes.All` or `combinatorics.Permutations` | `range` over it directly, or wrap it: `stream.FromSeq(primes.All[int]())` |
   | `s := sv.Stream()` (`*primes.Sieve`) | `s := stream.FromSeq(sv.All())` |
   | `for _, p := range sequences.Farey(n).ToSlice()` | `for a, b := range sequences.Farey(n)` (also `numtheory.AmicablePairs`); as a stream of pairs, `stream.FromSeq2(sequences.Farey(n))` |
   | `primes.PrevPrime(n)`, `numtheory.ModInverse(a, m)`, `ModSqrt`, `MultiplicativeOrder`, `figurate.PolygonalIndex` as `Optional` | `v, ok := ...`; or `optional.OfOk(...)` to keep the `Optional` |
   | `numtheory.CRT(rs, ms)` as `Optional` of a pair | `x, m, ok := numtheory.CRT(rs, ms)` |
   | `numtheory.Pell(d)` | `x, y, ok := numtheory.Pell(d)` |
   | `numtheory.SumOfTwoSquares(n)` | `a, b, ok := numtheory.SumOfTwoSquares(n)` |
   | `sequences.LongestCollatz(limit)` as a pair | `start, length := sequences.LongestCollatz(limit)` |
   | `numtheory.FactorizeBig(n)` | `for p, e := range numtheory.FactorsBig(n)` |
   | `h.ToVec2()` (`geometry.Hex`) | `h.Vec2()` |
6. Check for one change that the compiler does not report: `combinatorics.Factorial` and `figurate.NthTriangular`, `NthSquare`, `NthPentagonal`, `NthHexagonal` and `NthPolygonal` panic when the result does not fit in the type, where v4 returned a wrapped value. If you relied on the wrapping, for example to compute modulo 2^64, compute it with ordinary arithmetic instead. For large values, use a wider type or `FactorialBig`.

# Upgrading from v3 to v4

Change imports from `github.com/t1sk3/eulerlib/v3/...` to `github.com/t1sk3/eulerlib/v4/...`, then use the tables below. If your `go.mod` still requires `github.com/t1sk3/go-utils/types`, run `go get github.com/t1sk3/go-utils/types@none`.

| v3 package | v4 |
|---|---|
| `prime_numbers` | `primes` |
| `num_theory` | `numtheory`, `combinatorics`, `digits` |
| `etc` | `digits`, `numtheory`, go-utils `stream`, the standard library (below) |
| `vector` | go-utils `types/vector` + `geometry` |
| `utils` | removed: use type parameters with `constraints.*` |

## `etc`

| v3 | v4 |
|---|---|
| `Min(a, b, …)`, `Max(…)` | builtin `min`, `max`; `slices.Min`/`slices.Max` for slices |
| `Sum(s)` | `stream.Sum(stream.FromSlice(s))`; for complex numbers `stream.FromSlice(s).Fold(0, func(a, v E) E { return a + v })` |
| `Product(s)` | `stream.FromSlice(s).Collect(numtheory.Product[E]())` |
| `Filter(s, f)`, `Map(s, f)` | `stream.FromSlice(s).Filter(f).ToSlice()`, `stream.FromSlice(s).Map(f).ToSlice()` |
| `Sort(s, less)` | `slices.SortFunc(s, cmp)` (the comparator returns an `int`) |
| `Unique(s)`, `RemoveDuplicates(s)` | `stream.Distinct(stream.FromSlice(s)).ToSlice()` (keeps first occurrences) |
| `RemoveDuplicatesFunc`, `RemoveDuplicates2`, `RemoveDuplicateSlices` | `stream.FromSlice(s).DistinctBy(key).ToSlice()` |
| `UniqueCount(s)` | `stream.FromSlice(s).CountBy(stream.Identity[E])` |
| `MostFrequent(s)` | `counts := stream.FromSlice(s).CountBy(stream.Identity[E])`, then `stream.FromMap(counts).Max(func(a, b pair.Pair[E, int]) int { return a.Second - b.Second })` (ties are resolved arbitrarily) |
| `SliceContains(s, v)`, `SliceContainsAny(s, v, f)` | `slices.Contains(s, v)`, `slices.ContainsFunc(s, func(x E) bool { return f(x, v) })` |
| `CountOccurrenceInSlice(s, v)` | `stream.FromSlice(s).Filter(stream.Equal(v)).Count()` |
| `RemoveFromSlice(s, i)` | `slices.Delete(s, i, i+1)` |
| `GenerateSlice(n, v)` | `slices.Repeat([]E{v}, n)` |
| `Range(a, b)`, `RangeStep(a, b, step)` | `stream.Range(a, b).ToSlice()`; `stream.IterateWhile(a, func(x E) bool { return x < b }, func(x E) E { return x + step }).ToSlice()` |
| `MakeSliceOf(n, f)` | `stream.Range(0, n).Map(f).ToSlice()` |
| `FirstMatching(start, step, p)` | `stream.Iterate(start, func(x E) E { return x + step }).Filter(p).FindFirst()` |
| `JoinSliceString(s)`, `JoinSlice(s)` | `strings.Join(s, "")`, `digits.ConcatString(s...)` (or `digits.Concat` for a number) |
| `ReverseString(s)` | `r := []rune(s); slices.Reverse(r); string(r)`; for numbers `digits.Reverse(n)` |
| `IsPalindrome(s)` | `digits.IsPalindromeString(s)`; numbers: `digits.IsPalindrome(n)`, `digits.IsPalindromeInBase(n, b)` |
| `MakeIntSlice(n)` | `digits.Of(n)` |
| `IsPandigital(n)` | `digits.IsPandigital(n)`. **Stricter:** digits 1–9 exactly once (v3 only checked that each was present) |
| `IsPandigitalInBase(n, b)`, `IsPandigitalInBaseString(s, b)` | `digits.IsPandigitalInBase(n, b)`, `digits.IsPandigitalString(s, b)` |
| `DecimalToBase(n, b)` | `digits.ToBase(n, b)`; panics on a base outside 2..62 instead of returning `""` |
| `Totient`, `Phi`, `ListTotients`, `ListMobius` | `numtheory.Totient`, `numtheory.TotientSieve`, `numtheory.MobiusSieve` (`Phi` removed) |
| `Abs`, `SumOfSquares`, `SquareOfSum` | `numtheory.Abs`, `numtheory.SumOfSquares`, `numtheory.SquareOfSum` |
| `CreateFile`, `CreateFileWithContent`, `ReadFile`, `FileExists` | `os.Create`, `os.WriteFile`, `os.ReadFile`, `os.Stat` |

## `num_theory`

| v3 | v4 |
|---|---|
| `Reduce(s, f)`, `ReduceWithInit(init, s, f)` | `stream.FromSlice(s).Reduce(f)`, `stream.FromSlice(s).Fold(init, f)` |
| `MaxInSlice`, `Lcd` | `slices.Max`, `numtheory.Lcm` |
| `Factorize(n) map[E]E` | `numtheory.Factorize(n) map[E]int`, or `numtheory.Factors(n)` (`iter.Seq2`) |
| `FactorizeSPF(n, spf)` | `numtheory.FactorizeSPF(n, spf) map[E]int`, or `numtheory.FactorsSPF` |
| `FactorizeBigInt`, `PrimeFactorsBigInt` | `numtheory.FactorizeBig(n) []pair.Pair[*big.Int, int]` |
| `PowMod(x, y, p) int64` | `numtheory.PowMod(x, y, m) E`, exact for any modulus |
| `PowBigInt` | `numtheory.PowBig` |
| `Pow(b, n E)` | `numtheory.Pow(b E, n int)` |
| `Permutations(arr) [][]E` | `combinatorics.Permutations(arr)` (stream, doesn't modify `arr`) |
| `Combinations(set, n)` | `combinatorics.Combinations(set, k)`; all sizes: `combinatorics.Subsets(set)` |
| `PermutationCount`, `Factorial`, `Binomial`, `Partition` | `combinatorics.*`, same names |
| `FactorialBigInt` | `combinatorics.FactorialBig` |
| `FactorialDigitSum` | `combinatorics.DigitFactorialSum` |
| `DigitSum`, `DigitSumString`, `DigitCount` | `digits.Sum`, `digits.SumString`, `digits.Count` (returns `int`) |
| `AmicablePairsBelow(limit) []Pair` | `numtheory.AmicablePairs(limit)` (stream; both members now < limit) |
| `Divisors`, `CountDivisors`, `SumDivisors`, `Gcd`, `Lcm`, … | `numtheory.*`. `Divisors` is now sorted, `CountDivisors` returns `int`, `Gcd()` returns 0 instead of panicking |

## `prime_numbers`

| v3 | v4 |
|---|---|
| `IsPrime`, `NextPrime` | `primes.IsPrime`, `primes.NextPrime` |
| `ListPrimality(n)` | `primes.NewSieve(n)` (`Has`, `All`, `Stream`, `Count`) |
| `ListPrimes(n)` | `primes.UpTo(n)` |
| `ListSmallestPrimeFactors(n)` | `primes.SmallestFactorSieve(n)` |
| `FirstNPrimes(n)` | `primes.First[E](n)` |
| `Primes()` | `primes.All[E]()` |
| `PrimeCount(s, e)`, `SumPrimes(s, e)` | `primes.Count(s, e)`, `primes.Sum(s, e)` |
| `PrimeGenerator(limit)` | `primes.All[E]().TakeWhile(stream.AtMost(limit)).All()` |
| `PrimeNumberIterator`, `NewPrimeNumberIterator` | `primes.From(n)`, or `iter.Pull(primes.All[E]().All())` if you need a `next()` function |

## `fibonacci`, `figurate`, `sequences`, `pythagoras`

| v3 | v4 |
|---|---|
| `GenFibo`, `GenFiboBig` (channels) | `fibonacci.All[E]()`, `fibonacci.AllBig()` |
| `Fibonacci(limit)`, `FibonacciBig(limit)` | `fibonacci.First[E](n)`; note v4 starts at F(0) = 0 |
| `FibonacciSingle(n) int64`, `FibonacciSingleBig(n)` | `fibonacci.Nth[E](n) E`, `fibonacci.NthBig(n)` |
| `figurate.IsPentagonal(0)`, `IsHexagonal(0)` | now `true`, like `IsTriangular(0)` |
| `sequences.Collatz(n) []E` | `sequences.Collatz(n).ToSlice()` (stream; panics instead of overflowing E) |
| `pythagoras.IsTriplet` | unchanged; new `Triplet` type and triplet streams |

## `vector`

| v3 | v4 |
|---|---|
| `vector.NewVector([]E)` / `*Vector[E]` | `vector.Of(xs...)` → `vector.VecN[E]` (a slice: `v[i]`, `len(v)`, `range v`) |
| `.Len()`, `.At(i)`, `.Set(i, e)`, `.Elements()`, `.Swap(i, j)` | `len(v)`, `v[i]`, `v[i] = e`, `v.Clone()`, `v[i], v[j] = v[j], v[i]` |
| `NewVector2(x, y)`, `NewVector3(x, y, z)` | `vector.Of2(x, y)`, `vector.Of3(x, y, z)` (values, with `X`, `Y`, `Z` fields) |
| `.X()`, `.SetX(x)` | `.X`, `v.X = x` |
| `AsVector2(v)`, `AsVector3(v)` | `v.ToVec2()`, `v.ToVec3()` |
| `AreColinear`, `Quadrant`, `SameQuadrant` | `geometry.*`, taking `vector.Vec2` values |
| `HexCoordinate`, `NewHexCoordinate(q, r)` | `geometry.Hex[E]{Q, R}`, `geometry.HexOf(q, r)` |
| `HexAreColinear`, `HexSameQuadrant`, `CartesianToHex`, `HexToCartesian`, `RoundHex` | `geometry.*`, same names |

go-utils vectors use `constraints.Number`, so complex-valued vectors are no longer supported.

## `progress`

| v3 | v4 |
|---|---|
| `ProgressBar(slice)` | `progress.Slice(slice)` |
| `ProgressBarN(n)` | `progress.N(n)` |
| `Spinner()` | unchanged |
