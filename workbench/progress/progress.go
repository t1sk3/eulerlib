// Package progress renders a live progress bar while ranging over a slice,
// a count, an iter.Seq or a go-utils Stream. Rendering is delegated to
// github.com/schollz/progressbar/v3.
package progress

import (
	"fmt"
	"io"
	"iter"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
	"github.com/t1sk3/go-utils/stream"
)

// Option configures the underlying progress bar. It's an alias for
// progressbar.Option, so any option from that package works here too —
// see https://pkg.go.dev/github.com/schollz/progressbar/v3#Option.
type Option = progressbar.Option

// WithWidth sets the number of characters used to render the bar itself.
func WithWidth(width int) Option {
	return progressbar.OptionSetWidth(width)
}

// WithWriter sets where the bar is rendered (default os.Stderr).
func WithWriter(w io.Writer) Option {
	return func(pb *progressbar.ProgressBar) {
		progressbar.OptionSetWriter(w)(pb)
		progressbar.OptionOnCompletion(func() { fmt.Fprintln(w) })(pb)
	}
}

// WithLabel sets a description printed before the bar.
func WithLabel(label string) Option {
	return progressbar.OptionSetDescription(label)
}

// newBar builds a progress bar with sane, good-looking defaults (mirroring
// progressbar.Default), letting opts override any of them.
func newBar(total int, opts ...Option) *progressbar.ProgressBar {
	defaults := []Option{
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetWidth(10),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionThrottle(65 * time.Millisecond),
		progressbar.OptionOnCompletion(func() {}),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionFullWidth(),
		progressbar.OptionSetRenderBlankState(true),
	}
	return progressbar.NewOptions(total, append(defaults, opts...)...)
}

// Slice ranges over s exactly like range does, drawing a live progress
// bar (default: to stderr) as iteration proceeds:
//
//	for i, e := range progress.Slice(s) {
//	    ...
//	}
//
// The bar is created when iteration starts, so ranging over the result
// twice draws two bars. If the loop ends early (break, return or a panic
// in its body), the bar's last frame shows the count reached, not the
// total.
func Slice[T any](s []T, opts ...Option) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		drive(upTo(len(s)), len(s), opts, func(i int) bool { return yield(i, s[i]) })
	}
}

// N ranges over [0, n) like range does over an integer, drawing a live
// progress bar as iteration proceeds:
//
//	for i := range progress.N(n) {
//	    ...
//	}
//
// Like Slice, the last frame shows the count reached if the loop ends
// early.
func N(n int, opts ...Option) iter.Seq[int] {
	return func(yield func(int) bool) {
		drive(upTo(n), n, opts, yield)
	}
}

// Spinner ranges over an unbounded count 0, 1, 2, ..., drawing a live
// spinner (no percentage or ETA, since the total is unknown). Useful for
// open-ended searches; break out of the loop once you are done, and the
// last frame shows how many values were used:
//
//	for i := range progress.Spinner() {
//	    if found(i) {
//	        break
//	    }
//	}
func Spinner(opts ...Option) iter.Seq[int] {
	return func(yield func(int) bool) {
		drive(func(yield func(int) bool) {
			for i := 0; yield(i); i++ {
			}
		}, -1, opts, yield)
	}
}

// Seq ranges over seq, drawing a progress bar that expects total elements:
//
//	for p := range progress.Seq(primes.Between(2, 2_000_000), 148_933) {
//		...
//	}
//
// With total < 0 it draws a spinner instead, for sequences of unknown
// length. The last frame shows the number of elements actually used: less
// than total if the loop ends early or seq is shorter than total.
func Seq[T any](seq iter.Seq[T], total int, opts ...Option) iter.Seq[T] {
	return func(yield func(T) bool) {
		drive(seq, total, opts, yield)
	}
}

// upTo returns the sequence 0, 1, ..., n-1.
func upTo(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// drive passes the elements of seq to yield until either stops, advancing
// a new bar that expects total elements (a spinner for total < 0) by one
// before each element. Once it stops, for whatever reason, including a
// panic in yield, the bar's last frame shows the true count; see finish.
func drive[T any](seq iter.Seq[T], total int, opts []Option, yield func(T) bool) {
	bar := newBar(total, opts...)
	count := 0
	defer func() { finish(bar, count, total) }()
	for e := range seq {
		count++
		bar.Add(1)
		if !yield(e) {
			return
		}
	}
}

// finish draws the bar's last frame after count of total elements.
//
// A spinner (total < 0) counts without a maximum, and Finish draws that
// count as it is. Finish also stops the goroutine the bar runs to animate a
// spinner, so it must be called.
//
// For a known total, once count reached total the bar has already drawn its
// full frame and run its completion callback (WithWriter's newline) on the
// Add that got there, or on its first frame for total 0. Otherwise Finish
// would wrongly fill the bar to total, and the most recent Add may not have
// been drawn, because the bar throttles redraws. So the throttle is lifted,
// the current state is drawn once more, and Exit runs the completion
// callback once without changing the count.
func finish(bar *progressbar.ProgressBar, count, total int) {
	switch {
	case total < 0:
		bar.Finish()
	case count < total:
		// An Option is a function on the bar, so it can be applied after
		// construction. Nothing else touches a bar of known length: the bar
		// starts its animation goroutine only for spinners.
		progressbar.OptionThrottle(0)(bar)
		bar.RenderBlank()
		bar.Exit()
	}
}

// Stream returns s with a progress bar that advances as elements are
// pulled through it; see Seq. The bar is drawn each time the returned
// stream is consumed:
//
//	sum := stream.Sum(progress.Stream(primes.BetweenStream(2, 2_000_000), 148_933))
func Stream[T any](s stream.Stream[T], total int, opts ...Option) stream.Stream[T] {
	return stream.FromSeq(Seq(s.All(), total, opts...))
}
