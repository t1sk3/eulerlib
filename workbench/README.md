# workbench

Tools for working on a problem rather than solving it: progress bars over loops, a stopwatch, and scatter plots of intermediate results. It is a separate module in the [eulerlib](https://github.com/t1sk3/eulerlib) repository, so the number-theory library does not need its dependencies.

```
go get github.com/t1sk3/eulerlib/workbench
```

It requires Go 1.27 or later.

| Package | Covers |
|---|---|
| [`progress`](https://pkg.go.dev/github.com/t1sk3/eulerlib/workbench/progress) | Progress bars over slices, counts, `iter.Seq`s and streams. Uses [progressbar](https://github.com/schollz/progressbar). |
| [`stopwatch`](https://pkg.go.dev/github.com/t1sk3/eulerlib/workbench/stopwatch) | Timing a run. No dependencies. |
| [`plot`](https://pkg.go.dev/github.com/t1sk3/eulerlib/workbench/plot) | HTML scatter plots in 2D and 3D, and CSV export. Uses [go-echarts](https://github.com/go-echarts/go-echarts). |

```go
defer stopwatch.Start("sum of squares")() // prints the elapsed time on return
sum := 0
for n := range progress.N(1_000_000) { // draws a bar on stderr
	sum += n * n
}
fmt.Println(sum)
```

## Relation to eulerlib

These packages used to be part of `github.com/t1sk3/eulerlib/v4`, and the API here is the same. The packages in eulerlib v4 keep working: from eulerlib v4.2.0 they are deprecated wrappers around this module, so existing code needs no change. New code should import this module. eulerlib v5, if there is one, will drop them.

## Stability

The module follows [semantic versioning](https://semver.org/) from v1.0.0. Releases are tagged `workbench/vX.Y.Z`, separately from eulerlib.

As in eulerlib, `progress.Stream` and the `plot` point constructors use types from [go-utils](https://github.com/t1sk3/go-utils), which is at v0. eulerlib's readme explains [what that means for you](../readme.md#dependencies-and-stability).

Changes are listed in [CHANGELOG.md](CHANGELOG.md). The check suite and release checklist are in the repository's [CONTRIBUTING.md](../CONTRIBUTING.md).

## License

[MIT](../LICENSE)
