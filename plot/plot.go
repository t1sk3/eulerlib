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

// Option is [wplot.Option].
type Option = wplot.Option

// Point2D is [wplot.Point2D].
type Point2D[E constraints.Number] = wplot.Point2D[E]

// Point3D is [wplot.Point3D].
type Point3D[E constraints.Number] = wplot.Point3D[E]

// Scatter2D calls [wplot.Scatter2D].
func Scatter2D[E constraints.Number](points []Point2D[E], path string, opts ...Option) (string, error) {
	return wplot.Scatter2D(points, path, opts...)
}

// Scatter3D calls [wplot.Scatter3D].
func Scatter3D[E constraints.Number](points []Point3D[E], path string, opts ...Option) (string, error) {
	return wplot.Scatter3D(points, path, opts...)
}

// SaveCSV2D calls [wplot.SaveCSV2D].
func SaveCSV2D[E constraints.Number](points []Point2D[E], path string) error {
	return wplot.SaveCSV2D(points, path)
}

// SaveCSV3D calls [wplot.SaveCSV3D].
func SaveCSV3D[E constraints.Number](points []Point3D[E], path string) error {
	return wplot.SaveCSV3D(points, path)
}

// PointFromPair calls [wplot.PointFromPair].
func PointFromPair[E constraints.Number](p pair.Pair[E, E], label string) Point2D[E] {
	return wplot.PointFromPair(p, label)
}

// PointFromVec2 calls [wplot.PointFromVec2].
func PointFromVec2[E constraints.Number](v vector.Vec2[E], label string) Point2D[E] {
	return wplot.PointFromVec2(v, label)
}

// PointFromVec3 calls [wplot.PointFromVec3].
func PointFromVec3[E constraints.Number](v vector.Vec3[E], label string) Point3D[E] {
	return wplot.PointFromVec3(v, label)
}

// Points2D calls [wplot.Points2D].
func Points2D[E constraints.Number](seq iter.Seq[vector.Vec2[E]]) []Point2D[E] {
	return wplot.Points2D(seq)
}

// Points3D calls [wplot.Points3D].
func Points3D[E constraints.Number](seq iter.Seq[vector.Vec3[E]]) []Point3D[E] {
	return wplot.Points3D(seq)
}

// WithTitle calls [wplot.WithTitle].
func WithTitle(title string) Option { return wplot.WithTitle(title) }

// WithXLabel calls [wplot.WithXLabel].
func WithXLabel(label string) Option { return wplot.WithXLabel(label) }

// WithYLabel calls [wplot.WithYLabel].
func WithYLabel(label string) Option { return wplot.WithYLabel(label) }

// WithZLabel calls [wplot.WithZLabel].
func WithZLabel(label string) Option { return wplot.WithZLabel(label) }

// WithColor calls [wplot.WithColor].
func WithColor(color string) Option { return wplot.WithColor(color) }

// WithPointSize calls [wplot.WithPointSize].
func WithPointSize(size float32) Option { return wplot.WithPointSize(size) }

// WithSize calls [wplot.WithSize].
func WithSize(width, height int) Option { return wplot.WithSize(width, height) }

// WithTheme calls [wplot.WithTheme].
func WithTheme(theme string) Option { return wplot.WithTheme(theme) }
