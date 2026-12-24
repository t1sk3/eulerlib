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

// config collects the workbench options that the Option values stand for,
// in the order they were given. It holds a pointer so that it stays
// comparable, as it was before the package forwarded to the workbench.
type config struct {
	opts *[]wstopwatch.Option
}

// Option configures a stopwatch. Each one stands for the workbench option
// of the same name.
type Option func(*config)

// options applies opts in order, as the workbench does, and returns the
// workbench options they stand for.
func options(opts []Option) []wstopwatch.Option {
	var list []wstopwatch.Option
	c := config{opts: &list}
	for _, opt := range opts {
		opt(&c)
	}
	return list
}

// Start calls [wstopwatch.Start].
func Start(label string, opts ...Option) func() time.Duration {
	return wstopwatch.Start(label, options(opts)...)
}

// Time calls [wstopwatch.Time].
func Time(label string, fn func(), opts ...Option) time.Duration {
	return wstopwatch.Time(label, fn, options(opts)...)
}

// WithWriter stands for [wstopwatch.WithWriter].
func WithWriter(w io.Writer) Option {
	return func(c *config) { *c.opts = append(*c.opts, wstopwatch.WithWriter(w)) }
}
