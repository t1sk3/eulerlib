# Changelog

Changes to `github.com/t1sk3/eulerlib/workbench/v2` (and, up to v1, `github.com/t1sk3/eulerlib/workbench`). Releases are tagged `workbench/vX.Y.Z`. Dates are those of the tagged commit.

## Unreleased

## v2.0.0 (2026-12-27)

### Changed

- **Breaking:** the module path is now `github.com/t1sk3/eulerlib/workbench/v2`. Change imports from `github.com/t1sk3/eulerlib/workbench/...` to `github.com/t1sk3/eulerlib/workbench/v2/...`.
- **Breaking:** `plot.Scatter2D` and `Scatter3D` are replaced by `WriteScatter2D`/`WriteScatter3D`, which write the page to an `io.Writer`, and `SaveScatter2D`/`SaveScatter3D`, which write it to a file. Neither returns the HTML as a string; write to a `strings.Builder` if you need it.
- **Breaking:** `plot.SaveCSV2D` and `SaveCSV3D` take the path first: `SaveCSV2D(path, points)`.
- **Breaking:** requires go-utils v0.9.0, which moved its types to new modules. `plot.PointFromVec2`, `PointFromVec3`, `Points2D` and `Points3D` take `vector.Vec2` and `vector.Vec3` from `github.com/t1sk3/go-utils/geometry/vector`, and `PointFromPair` takes `pair.Pair` from `github.com/t1sk3/go-utils/core/pair`. The constraints come from `github.com/t1sk3/go-utils/core/constraints`. `progress.Stream` still takes a `stream.Stream` from `github.com/t1sk3/go-utils/stream`, whose path did not change.

### Added

- `plot.WriteCSV2D` and `WriteCSV3D`, which write CSV to an `io.Writer`.

## v1.0.0 (2026-12-24)

First release. `plot`, `progress` and `stopwatch` move here from `github.com/t1sk3/eulerlib/v4`, with the same API and behaviour as in eulerlib v4.1.1. The progress-bar fixes listed in eulerlib's v4.1.1 changelog are included.
