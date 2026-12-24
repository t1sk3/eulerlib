// Package stopwatch forwards to
// [github.com/t1sk3/eulerlib/workbench/stopwatch], a small helper for
// timing a run. The API and behaviour are the same; see that package for the
// documentation.
//
// Deprecated: Import github.com/t1sk3/eulerlib/workbench/stopwatch instead.
// This package is kept so that existing code keeps compiling, and will be
// removed in eulerlib v5.
package stopwatch

import (
	"io"
	"time"

	wstopwatch "github.com/t1sk3/eulerlib/workbench/stopwatch"
)

// Option is [wstopwatch.Option].
type Option = wstopwatch.Option

// Start calls [wstopwatch.Start].
func Start(label string, opts ...Option) func() time.Duration {
	return wstopwatch.Start(label, opts...)
}

// Time calls [wstopwatch.Time].
func Time(label string, fn func(), opts ...Option) time.Duration {
	return wstopwatch.Time(label, fn, opts...)
}

// WithWriter calls [wstopwatch.WithWriter].
func WithWriter(w io.Writer) Option { return wstopwatch.WithWriter(w) }
