# Roadmap: what should still go into v5

Status: proposal. Nothing here is decided. Written against main at 3438df4 (2026-12-27). Neither `v5.0.0` nor `workbench/v2.0.0` is tagged.

## The rule

**v5.0.0 should contain only what cannot be added later.** After the tag, a rename, a removal or a changed result needs v6 and a new import path. A new function needs only v5.1. So breaking changes come first, and new features wait unless a breaking change depends on them.

## Overview

| Step | What | Breaking | Priority |
|---|---|---|---|
| [0](#step-0-undo-the-release-headings) | Put the changelogs back to Unreleased | no | first |
| [1](#step-1-divisor-sums-that-say-what-they-sum) | Fix the misleading divisor-sum names | yes | **must** |
| [2](#step-2-one-rule-for-nth-and-factorial-overflow) | `figurate.Nth*` and `Factorial` panic instead of returning a wrong number | yes | **must** |
| [3](#step-3-go-utils-exposure) | Settle what v5 exposes from go-utils | yes | **must** |
| [4](#step-4-names) | Rename the confusing and inconsistent functions | yes | should |
| [5](#step-5-remove-what-does-not-belong) | Remove duplicates and helpers that are not number theory | yes | should |
| [6](#step-6-parameter-types) | Use `int` for counts, and accept unsigned types in `ModInverse` and `CRT` | yes | should |
| [7](#step-7-workbench-v2) | Clean up `progress` in the workbench | yes | should |
| [8](#step-8-prove-it-then-release) | Documentation, benchmarks, a beta, the release | no | **must** |
| [Later](#after-v500) | New functions and faster algorithms | no | v5.1 and up |

Steps 1 to 7 are one pull request each and can be merged in any order, except that steps 1, 4, 5 and 6 all edit `numtheory` and are easier one after the other.

## Step 0: undo the release headings

#41 and #42 dated the changelog sections 2026-12-27. Until the tags exist, `main` describes releases that did not happen.

- [ ] Remove the headings `## v5.0.0 (2026-12-27)` from `CHANGELOG.md` and `## v2.0.0 (2026-12-27)` from `workbench/CHANGELOG.md`, so that their entries are under `## Unreleased` again.

## Step 1: divisor sums that say what they sum

This is the most important one, because it gives a wrong answer to someone who trusts the names. For n = 6:

| Call | Result | Includes n itself |
|---|---|---|
| `Divisors(6)` | [1 2 3 6] | yes |
| `CountDivisors(6)` | 4 | yes |
| `DivisorCountSieve(6)[6]` | 4 | yes |
| `SumDivisors(6)` | 6 | **no** |
| `SigmaSieve(6)[6]` | 6 | **no** |

σ(6) is 12, so `SigmaSieve` does not compute σ. The documentation says so, but the names say otherwise. There is also no function that returns σ(n).

- [ ] Rename `SumDivisors` to `SumProperDivisors`.
- [ ] Rename `SigmaSieve` to `ProperDivisorSumSieve`.
- [ ] Do **not** give the old names a new meaning in v5. Code moving from v4 would still compile and return different numbers.
- [ ] Optional, and possible later: add `Sigma(n)` for σ(n).

## Step 2: one rule for `Nth` and `Factorial` overflow

Functions with the same shape handle a result that does not fit in different ways:

| Call | Result |
|---|---|
| `primes.Nth`, `fibonacci.Nth` | panic |
| `combinatorics.PermutationCount` | panics |
| `figurate.NthTriangular(int8(16))` | -120 (the answer is 136) |
| `combinatorics.Factorial(int64(21))` | -4249290049419214848 |

Each of these has exactly one input that decides the result, so a wrapped value is never useful, and the caller cannot detect it.

- [ ] `figurate.NthTriangular`, `NthSquare`, `NthPentagonal`, `NthHexagonal` and `NthPolygonal` panic when the result does not fit.
- [ ] `combinatorics.Factorial` panics when the result does not fit. `FactorialBig` and `FactorialsMod` cover large n.
- [ ] Keep wrapping in `Pow`, `Lcm`, `Product`, `primes.Sum`, `digits.Concat` and similar: they behave like Go arithmetic. Say in the overflow policy why the two groups differ.
- [ ] Decide what `figurate.Nth*` does for negative n, and document it.
- [ ] Benchmark before and after. The check must not slow down the `figurate` iterators, which already stop at the limit.

The compiler does not report this change, so it must be prominent in `docs/upgrading.md`.

## Step 3: go-utils exposure

Of the 182 exported functions (not counting methods), 136 mention `constraints.*`, 5 mention `vector.*` and 4 mention `stream.*`. All of it comes from modules at v0, which may break in any release. v5 promises stable signatures on top of that.

**Decision A: constraints and vectors.**

| Option | For | Against |
|---|---|---|
| A1. Tag go-utils `core` and `geometry` v1.0.0 before eulerlib v5.0.0 | Solves it at the source. No change to eulerlib's API. Both modules have the same owner as eulerlib | `core` also holds `optional` and `pair`, and v1 freezes those too |
| A2. Give eulerlib its own constraints | Independent of go-utils | Another package to maintain, and `vector` stays exposed |
| A3. Accept v0 | No work | One incompatible `core` release can stop eulerlib from compiling |

Recommendation: **A1**, after a check of `core` and `geometry` like the one in this document. I have not reviewed them for a v1. Moving from v0.1.0 to v1.0.0 keeps their import paths, so this does not strictly have to come first, but v5's stability promise is weaker until it is done.

**Decision B: the collectors.** `numtheory.Product`, `GcdOf`, `LcmOf` and `digits.SumOf` are the only reason the library imports `stream`. Because of them, a break in `stream` stops `numtheory` and `digits` from compiling, even for users who never use a stream.

- [ ] Move them to a small package of their own, for example `collect.Product`, `collect.Gcd`, `collect.Lcm` and `collect.DigitSum`. The integration stays, and only its users depend on `stream`. This also removes the unclear name `SumOf`, which adds up digit sums, not elements.

**Either way:**

- [ ] Replace the internal use of `pair` in `memo` with a local struct.
- [ ] Add the CI job that runs the tests against the newest go-utils. `v5-scope.md` recommended it (option 2C), and it does not exist yet.

## Step 4: names

| Now | Proposed | Why |
|---|---|---|
| `combinatorics.Partition(n)` | `PartitionCount(n)` | One letter away from `Partitions(n)`, which enumerates. Matches `PermutationCount` |
| `combinatorics.DigitFactorialSum` | `digits.FactorialSum` | A digit function, next to `digits.PowerSum` |
| `digits.OfBigInt`, `SumBigInt` | `OfBig`, `SumBig` | Everything else uses the suffix `Big`: `NthBig`, `FactorialBig`, `FactorsBig`, `IsPrimeBig` |
| `geometry.AreColinear`, `HexAreColinear` | `AreCollinear`, `HexAreCollinear` | The usual spelling |

The compiler reports all of these.

**Limits.** `AmicablePairs(limit)`, `CollatzLengths(limit)` and `LongestCollatz(limit)` exclude the limit, while `NewSieve(limit)` and every table function include it: `CollatzLengths(5)` has 5 elements and `TotientSieve(5)` has 6.

- [ ] Keep the behaviour, and rename the parameter of the three to `below`. Making them inclusive would be more uniform, but would change results without a compile error. The rename is not breaking.

## Step 5: remove what does not belong

The `...Stream` functions were removed because each one only wrapped another call. The same reasoning applies here:

| Remove | Use instead | Why |
|---|---|---|
| `numtheory.FactorizeSPF(n, spf)` | `maps.Collect(FactorsSPF(n, spf))` | A one-line wrapper |
| `digits.SumDigitString(s)` | `digits.SumString(s)` | Same job without the check: for `"-12a"` it returns 305 and `SumString` returns 3 |
| `numtheory.ToRadians(deg)` | `deg * math.Pi / 180` | Not number theory |
| `numtheory.FloatIsInteger(x)` | `x == math.Trunc(x) && !math.IsInf(x, 0)` | Not number theory |
| `numtheory.PowBigFloat(b, n)` | a loop over `big.Float.Mul` | Not number theory. The standard library has no direct replacement, so keep it if you use it |

Keep `Factorize`. It is also a one-line wrapper, but it is the most natural first call for a new user.

- [ ] Before removing `SumDigitString`, measure how much faster it is than `SumString`. If that matters, make `SumString` faster instead.

## Step 6: parameter types

- [ ] `FactorialBig(n int64)`, `fibonacci.NthBig(n int64)` and `PowBig(b, n int64)` take `int`, like `Catalan`, `Bell`, `Derangements` and `Nth`. Callers with an `int` variable no longer need a conversion.
- [ ] `ModInverse` and `CRT` accept every integer type. Today `ModInverse(uint64(3), 11)` does not compile, although `ModSqrt`, `PowMod`, `MulMod` and `MultiplicativeOrder` accept `uint64`. `ExtGcd` stays signed, because its coefficients can be negative.

The second point may be possible in a minor release, because it only accepts more types. I have not checked what gorelease says about it.

## Step 7: workbench v2

- [ ] Remove `progress.Stream`. It is `stream.FromSeq(progress.Seq(s.All(), total))`, the same kind of wrapper as the ones removed from eulerlib. When those were removed I argued that this one was different. It is not. Without it, the workbench no longer exposes `stream`.
- [ ] Make `progress.Option` a type of the workbench. It is now an alias of `progressbar.Option`, so a new major version of that library would force a new major version of the workbench. The cost is that its other options can no longer be passed directly; add those you use as `With...` functions.

`plot` was reworked in #44, and `stopwatch` needs nothing.

## Step 8: prove it, then release

- [ ] **Performance:** re-measure `docs/performance.md` on the MacBook, after steps 1 to 7. The current numbers are from b805881, before v5.
- [ ] **Examples:** `numtheory` has 8 runnable examples for 58 functions, and `combinatorics` 2 for 24. Start with functions that return several values or take tables: `CRT`, `Pell`, `FactorsSPF`, `PerfectPower`, `FactorialsMod`, `BinomialMod`.
- [ ] **Overflow section** of the readme and `CONTRIBUTING.md`: update for step 2.
- [ ] **Upgrade guide:** one table for v4 to v5 with every rename, and a separate list of changes the compiler does not report.
- [ ] **Beta:** tag `v5.0.0-beta.1`, and solve five to ten problems with it as an ordinary user. `go get` does not select a beta unless asked, so the API can still change.
- [ ] **Release:** date the changelogs and follow the checklist in `CONTRIBUTING.md`.

v5.0.0 is ready when every **must** is done, every **should** is done or explicitly rejected here, and the beta led to no more breaking changes.

## After v5.0.0

These are additions or speedups, so they can be minor or patch releases. They are ideas from reading the API, not requests from users, and each needs a real problem behind it first.

**Faster, same results**
- `SumOfTwoSquares` tries every a. For a 62-bit n without a solution it took 3.3 s on a small cloud machine. The factorization of n shows quickly whether a solution exists.
- `FactorsBig` uses trial division, so it is not usable when n has two large prime factors. Pollard's rho would extend it.

**New functions**
- Single-value versions of tables: `Mobius(n)` next to `MobiusSieve`, and σ(n) if step 1 leaves it out.
- `numtheory`: Carmichael's function, the radical, the discrete logarithm.
- `paths`: return the path as well as its cost.
- A type for the smallest-prime-factor table, so that `FactorsSPF` cannot be given an invalid slice.

## Considered and left alone

- **`NextPrime` panics while `PrevPrime` returns `ok`.** This follows the policy: below 2 there is no prime, while the next prime exists but does not fit in the type.
- **`Nth` counts from 1 in `primes` and from 0 in `fibonacci`.** Both follow the usual notation, p(1) = 2 and F(0) = 0.
- **`Binomial` returns a `*big.Int` while `Factorial` returns E.** Binomials overflow for small inputs, and `BinomialMod` covers modular use.
- **`primes.First` and `fibonacci.First` return fewer than n values** when the rest do not fit. It is documented, and the length shows it.
- **Splitting or merging packages.** The current packages are clear, and moving them would change every import for little gain.
