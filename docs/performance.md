# Performance

These are measurements, not guarantees. They show how the alternatives in [Choosing the right function](../readme.md#choosing-the-right-function) compare with each other. Absolute times depend on the machine.

## Setup

- CPU: Apple M5 (10 cores; every benchmark runs on one)
- OS: macOS 27.3.1, darwin/arm64
- Go: go1.27.5
- Code: eulerlib main at b805881, plus the benchmark file added in this change
- Each benchmark ran 10 times. The tables show the median and the 95% confidence interval, as reported by [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).

## Alternatives that answer the same question

The benchmarks are in [choose_bench_test.go](../choose_bench_test.go). Reproduce them with:

```sh
go test -run '^$' -bench . -count 10 . | tee bench.txt
go run golang.org/x/perf/cmd/benchstat@latest bench.txt
```

```
                                │     sec/op     │
CountPrimesTo1e7/IsPrime-10          244.0m ± 0%
CountPrimesTo1e7/NewSieve-10         9.913m ± 0%
CountPrimesTo1e7/Count-10            10.56m ± 0%
CountPrimesTo1e7/Pi-10               97.79µ ± 6%
SumPrimesTo1e7/Sum-10                10.60m ± 1%
SumPrimesTo1e7/SumUpTo-10            128.4µ ± 1%
PrimesInWindowAt1e12/IsPrime-10      308.8m ± 0%
PrimesInWindowAt1e12/Between-10      3.268m ± 0%
IsPrimeScattered-10                  654.6n ± 8%
TotientsTo1e6/Totient-10             131.4m ± 0%
TotientsTo1e6/TotientSieve-10        3.815m ± 1%
FactorizeTo1e6/Factors-10            134.3m ± 0%
FactorizeTo1e6/FactorsSPF-10         18.58m ± 0%
geomean                              5.332m
```

What each benchmark does:

| Benchmark | Work per operation |
|---|---|
| `CountPrimesTo1e7/*` | Count the primes ≤ 10^7: `IsPrime` on every n, `NewSieve(1e7).Count()`, `Count(0, 1e7)` (segmented sieve), `Pi(1e7)` |
| `SumPrimesTo1e7/*` | Sum the primes ≤ 10^7: `Sum(0, 1e7)` (segmented sieve), `SumUpTo(1e7)` |
| `PrimesInWindowAt1e12/*` | Count the primes in [10^12, 10^12 + 10^6]: `IsPrime` on every odd n, or `Between` |
| `IsPrimeScattered` | One `IsPrime` on a random odd 64-bit value |
| `TotientsTo1e6/*` | φ(n) for every n ≤ 10^6: `Totient` on every n, or `TotientSieve(1e6)` |
| `FactorizeTo1e6/*` | Factorize every n ≤ 10^6: `Factors` on every n, or `SmallestFactorSieve(1e6)` followed by `FactorsSPF` on every n (the time includes building the table) |

## IsPrime by input size

`IsPrime` uses Miller–Rabin with the bases 2, 7 and 61 and 64-bit arithmetic below 2^32, and 12 bases with 128-bit products above. Each sub-benchmark cycles through 1024 random odd values from its range: below 10^4, in [2^31, 2^32), and in [2^62, 2^64). `sweep5e6` tests every n below 5,000,000. These are the "after" results from [#27](https://github.com/t1sk3/eulerlib/pull/27), measured on the same machine and Go version:

```sh
go test -run '^$' -bench BenchmarkIsPrime -count 10 ./internal/mathx
```

```
                    │   sec/op    │
IsPrime/small-10      12.29n ± 0%
IsPrime/32bit-10      36.31n ± 0%
IsPrime/64bit-10      612.9n ± 3%
IsPrime/sweep5e6-10   128.1m ± 6%
geomean               2.433µ
```
