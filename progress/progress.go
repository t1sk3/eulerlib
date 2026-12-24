// Package progress forwards to
// [github.com/t1sk3/eulerlib/workbench/progress], which draws a progress
// bar while ranging over a slice, a count, an iter.Seq or a go-utils Stream.
// The API and behaviour are the same; see that package for the
// documentation.
//
// Deprecated: Import github.com/t1sk3/eulerlib/workbench/progress instead.
// This package is kept so that existing code keeps compiling, and will be
// removed in eulerlib v5.
package progress

import (
	"io"
	"iter"

	wprogress "github.com/t1sk3/eulerlib/workbench/progress"
	"github.com/t1sk3/go-utils/stream"
)

// Option is [wprogress.Option].
type Option = wprogress.Option

// Slice calls [wprogress.Slice].
func Slice[T any](s []T, opts ...Option) iter.Seq2[int, T] { return wprogress.Slice(s, opts...) }

// N calls [wprogress.N].
func N(n int, opts ...Option) iter.Seq[int] { return wprogress.N(n, opts...) }

// Spinner calls [wprogress.Spinner].
func Spinner(opts ...Option) iter.Seq[int] { return wprogress.Spinner(opts...) }

// Seq calls [wprogress.Seq].
func Seq[T any](seq iter.Seq[T], total int, opts ...Option) iter.Seq[T] {
	return wprogress.Seq(seq, total, opts...)
}

// Stream calls [wprogress.Stream].
func Stream[T any](s stream.Stream[T], total int, opts ...Option) stream.Stream[T] {
	return wprogress.Stream(s, total, opts...)
}

// WithLabel calls [wprogress.WithLabel].
func WithLabel(label string) Option { return wprogress.WithLabel(label) }

// WithWidth calls [wprogress.WithWidth].
func WithWidth(width int) Option { return wprogress.WithWidth(width) }

// WithWriter calls [wprogress.WithWriter].
func WithWriter(w io.Writer) Option { return wprogress.WithWriter(w) }
