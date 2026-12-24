// Package plot forwards to [github.com/t1sk3/eulerlib/workbench/plot],
// which renders 2D and 3D scatter plots as HTML files and exports points as
// CSV. The API and behaviour are the same; see that package for the
// documentation.
//
// Deprecated: Import github.com/t1sk3/eulerlib/workbench/plot instead. This
// package is kept so that existing code keeps compiling, and will be removed
// in eulerlib v5.
package plot

import (
	"iter"

	wplot "github.com/t1sk3/eulerlib/workbench/plot"
	"github.com/t1sk3/go-utils/types/constraints"
	"github.com/t1sk3/go-utils/types/pair"
	"github.com/t1sk3/go-utils/types/vector"
)

// Point2D is a single labeled data point to plot in two dimensions. Label
// is optional — leave it empty to plot a bare point (it still shows its
// coordinates in the hover tooltip). It has the same fields as
// [wplot.Point2D], so either converts to the other.
type Point2D[E constraints.Number] struct {
	X, Y  E
	Label string
}

// Point3D is a single labeled data point to plot in three dimensions.
// Label is optional — leave it empty to plot a bare point (it still shows
// its coordinates in the hover tooltip). It has the same fields as
// [wplot.Point3D], so either converts to the other.
type Point3D[E constraints.Number] struct {
	X, Y, Z E
	Label   string
}

// config collects the workbench options that the Option values stand for,
// in the order they were given. It holds a pointer so that it stays
// comparable, as it was before the package forwarded to the workbench.
type config struct {
	opts *[]wplot.Option
}

// Option configures a plot. Pass zero or more to Scatter2D/Scatter3D; any
// left unset fall back to sane defaults. Each one stands for the workbench
// option of the same name.
type Option func(*config)

// with returns an Option that passes o on to the workbench.
func with(o wplot.Option) Option {
	return func(c *config) { *c.opts = append(*c.opts, o) }
}

// options applies opts in order, as the workbench does, and returns the
// workbench options they stand for.
func options(opts []Option) []wplot.Option {
	var list []wplot.Option
	c := config{opts: &list}
	for _, opt := range opts {
		opt(&c)
	}
	return list
}

func to2D[E constraints.Number](points []Point2D[E]) []wplot.Point2D[E] {
	out := make([]wplot.Point2D[E], len(points))
	for i, p := range points {
		out[i] = wplot.Point2D[E](p)
	}
	return out
}

func to3D[E constraints.Number](points []Point3D[E]) []wplot.Point3D[E] {
	out := make([]wplot.Point3D[E], len(points))
	for i, p := range points {
		out[i] = wplot.Point3D[E](p)
	}
	return out
}

func from2D[E constraints.Number](points []wplot.Point2D[E]) []Point2D[E] {
	if points == nil {
		return nil
	}
	out := make([]Point2D[E], len(points))
	for i, p := range points {
		out[i] = Point2D[E](p)
	}
	return out
}

func from3D[E constraints.Number](points []wplot.Point3D[E]) []Point3D[E] {
	if points == nil {
		return nil
	}
	out := make([]Point3D[E], len(points))
	for i, p := range points {
		out[i] = Point3D[E](p)
	}
	return out
}

// Scatter2D calls [wplot.Scatter2D].
func Scatter2D[E constraints.Number](points []Point2D[E], path string, opts ...Option) (string, error) {
	return wplot.Scatter2D(to2D(points), path, options(opts)...)
}

// Scatter3D calls [wplot.Scatter3D].
func Scatter3D[E constraints.Number](points []Point3D[E], path string, opts ...Option) (string, error) {
	return wplot.Scatter3D(to3D(points), path, options(opts)...)
}

// SaveCSV2D calls [wplot.SaveCSV2D].
func SaveCSV2D[E constraints.Number](points []Point2D[E], path string) error {
	return wplot.SaveCSV2D(to2D(points), path)
}

// SaveCSV3D calls [wplot.SaveCSV3D].
func SaveCSV3D[E constraints.Number](points []Point3D[E], path string) error {
	return wplot.SaveCSV3D(to3D(points), path)
}

// PointFromPair calls [wplot.PointFromPair].
func PointFromPair[E constraints.Number](p pair.Pair[E, E], label string) Point2D[E] {
	return Point2D[E](wplot.PointFromPair(p, label))
}

// PointFromVec2 calls [wplot.PointFromVec2].
func PointFromVec2[E constraints.Number](v vector.Vec2[E], label string) Point2D[E] {
	return Point2D[E](wplot.PointFromVec2(v, label))
}

// PointFromVec3 calls [wplot.PointFromVec3].
func PointFromVec3[E constraints.Number](v vector.Vec3[E], label string) Point3D[E] {
	return Point3D[E](wplot.PointFromVec3(v, label))
}

// Points2D calls [wplot.Points2D].
func Points2D[E constraints.Number](seq iter.Seq[vector.Vec2[E]]) []Point2D[E] {
	return from2D(wplot.Points2D(seq))
}

// Points3D calls [wplot.Points3D].
func Points3D[E constraints.Number](seq iter.Seq[vector.Vec3[E]]) []Point3D[E] {
	return from3D(wplot.Points3D(seq))
}

// WithTitle stands for [wplot.WithTitle].
func WithTitle(title string) Option { return with(wplot.WithTitle(title)) }

// WithXLabel stands for [wplot.WithXLabel].
func WithXLabel(label string) Option { return with(wplot.WithXLabel(label)) }

// WithYLabel stands for [wplot.WithYLabel].
func WithYLabel(label string) Option { return with(wplot.WithYLabel(label)) }

// WithZLabel stands for [wplot.WithZLabel].
func WithZLabel(label string) Option { return with(wplot.WithZLabel(label)) }

// WithColor stands for [wplot.WithColor].
func WithColor(color string) Option { return with(wplot.WithColor(color)) }

// WithPointSize stands for [wplot.WithPointSize].
func WithPointSize(size float32) Option { return with(wplot.WithPointSize(size)) }

// WithSize stands for [wplot.WithSize].
func WithSize(width, height int) Option { return with(wplot.WithSize(width, height)) }

// WithTheme stands for [wplot.WithTheme].
func WithTheme(theme string) Option { return with(wplot.WithTheme(theme)) }
