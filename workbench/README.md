# workbench

Tools for working on a problem rather than solving it: progress bars over loops, a stopwatch, and scatter plots of intermediate results. It is a separate module in the [eulerlib](https://github.com/t1sk3/eulerlib) repository, so the number-theory library does not need its dependencies.

```
go get github.com/t1sk3/eulerlib/workbench/v2
```

It requires Go 1.27 or later.

| Package | Covers |
|---|---|
| [`progress`](https://pkg.go.dev/github.com/t1sk3/eulerlib/workbench/v2/progress) | Progress bars over slices, counts, `iter.Seq`s and streams. Uses [progressbar](https://github.com/schollz/progressbar). |
| [`stopwatch`](https://pkg.go.dev/github.com/t1sk3/eulerlib/workbench/v2/stopwatch) | Timing a run. No dependencies. |
| [`plot`](https://pkg.go.dev/github.com/t1sk3/eulerlib/workbench/v2/plot) | HTML scatter plots in 2D and 3D, and CSV export. Uses [go-echarts](https://github.com/go-echarts/go-echarts). |

```go
defer stopwatch.Start("sum of squares")() // prints the elapsed time on return
sum := 0
for n := range progress.N(1_000_000) { // draws a bar on stderr
	sum += n * n
}
fmt.Println(sum)
```

## Reference

### Progress bars — `progress`

| Function | Description |
|---|---|
| `Slice(s, opts...)` | `iter.Seq2[int, T]` over a slice |
| `N(n, opts...)` | `iter.Seq[int]` over `[0, n)` |
| `Spinner(opts...)` | Unbounded count with a spinner |
| `Seq(seq, total, opts...)`, `Stream(s, total, opts...)` | Wrap any `iter.Seq` (such as eulerlib's sequences) or go-utils stream; `total < 0` draws a spinner |
| `WithWidth`, `WithWriter`, `WithLabel` | Options; `Option` is an alias for `progressbar.Option`, so any of those works too |

The bar is created when iteration starts, so a sequence can be ranged over more than once. If the loop ends early, the last frame shows the count reached.

```go
const total = 1_000_000 // known up front, so the bar shows a percentage
squares := stream.Range(0, total).Map(func(i int) int { return i * i })
fmt.Println(stream.Sum(progress.Stream(squares, total)))
```

### Timing — `stopwatch`

`Start(label, opts...)` returns a stop func that prints `"<label>: <elapsed>"` and returns the duration; `Time(label, fn, opts...)` times `fn`. The only `Option` is `WithWriter(w)`, which redirects the output.

```go
defer stopwatch.Start("part 2")()
```

### Plotting — `plot`

| Function | Description |
|---|---|
| `WriteScatter2D(w, points, opts...)`, `WriteScatter3D` | Write an interactive HTML scatter plot (ECharts via [go-echarts](https://github.com/go-echarts/go-echarts)) to an `io.Writer` |
| `SaveScatter2D(path, points, opts...)`, `SaveScatter3D` | The same, into a file |
| `WriteCSV2D(w, points)`, `WriteCSV3D` | CSV export to an `io.Writer` |
| `SaveCSV2D(path, points)`, `SaveCSV3D` | CSV export into a file |
| `Point2D[E]{X, Y, Label}`, `Point3D[E]{X, Y, Z, Label}` | A point to plot; `Label` is optional |
| `PointFromVec2`, `PointFromVec3`, `PointFromPair`, `Points2D(seq)`, `Points3D(seq)` | Build points from go-utils vectors, pairs and `iter.Seq`s |

Options (type `Option`): `WithTitle`, `WithXLabel`, `WithYLabel`, `WithZLabel`, `WithSize`, `WithPointSize`, `WithColor`, `WithTheme`.

```go
pts := plot.Points2D(stream.RangeClosed(1, 10).
	Map(func(n int) vector.Vec2[int] { return vector.Of2(n, n*n) }).All())
if err := plot.SaveScatter2D("squares.html", pts, plot.WithTitle("y = x^2")); err != nil {
	log.Fatal(err)
}
```

## Relation to eulerlib

These packages used to be part of `github.com/t1sk3/eulerlib/v4`. In eulerlib v4.2.0 and later v4 releases they are deprecated wrappers around workbench v1. eulerlib v5 drops them: import this module instead.

## Stability

The module follows [semantic versioning](https://semver.org/) from v1.0.0. Releases are tagged `workbench/vX.Y.Z`, separately from eulerlib.

As in eulerlib, `progress.Stream` and the `plot` point constructors use types from [go-utils](https://github.com/t1sk3/go-utils), which is at v0. eulerlib's readme explains [what that means for you](../readme.md#dependencies-and-stability).

Changes are listed in [CHANGELOG.md](CHANGELOG.md). The check suite and release checklist are in the repository's [CONTRIBUTING.md](../CONTRIBUTING.md).

## License

[MIT](../LICENSE)
