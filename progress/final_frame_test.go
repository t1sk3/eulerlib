package progress_test

import (
	"bytes"
	"iter"
	"slices"
	"strings"
	"testing"

	"github.com/schollz/progressbar/v3"
	"github.com/t1sk3/eulerlib/v4/progress"
)

// finalFrame returns the last frame a terminal would show for out: the
// last non-blank segment between carriage returns and newlines.
func finalFrame(out string) string {
	frames := strings.FieldsFunc(out, func(r rune) bool { return r == '\r' || r == '\n' })
	for _, frame := range slices.Backward(frames) {
		if f := strings.TrimSpace(frame); f != "" {
			return f
		}
	}
	return ""
}

// throttles are the two settings every final-frame test runs with: the
// default 65 ms throttle (so the last Add before a break is usually not
// drawn) and no throttle.
var throttles = map[string][]progress.Option{
	"default throttle": nil,
	"no throttle":      {progressbar.OptionThrottle(0)},
}

// checkFinal fails t unless out ends on a frame showing count and has
// exactly one newline (the completion newline WithWriter adds).
func checkFinal(t *testing.T, out, count string) {
	t.Helper()
	if f := finalFrame(out); !strings.Contains(f, "("+count+",") {
		t.Errorf("final frame = %q, want it to show %s\nfull output: %q", f, count, out)
	}
	if n := strings.Count(out, "\n"); n != 1 {
		t.Errorf("output has %d newlines, want exactly 1: %q", n, out)
	}
}

func TestFinalFrame(t *testing.T) {
	// Each case ranges over a bar until stop returns true, and expects
	// the final frame to show want.
	type rangeFunc func(opts []progress.Option, stop func(i int) bool)
	upTo := func(n int) iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := range n {
				if !yield(i) {
					return
				}
			}
		}
	}
	cases := []struct {
		name string
		run  rangeFunc
		stop int // break after the element with this index; -1 never
		want string
	}{
		{"Slice break", func(o []progress.Option, stop func(int) bool) {
			for i := range progress.Slice(make([]int, 100), o...) {
				if stop(i) {
					break
				}
			}
		}, 9, "10/100"},
		{"Slice complete", func(o []progress.Option, stop func(int) bool) {
			for i := range progress.Slice(make([]int, 100), o...) {
				if stop(i) {
					break
				}
			}
		}, -1, "100/100"},
		{"N break", func(o []progress.Option, stop func(int) bool) {
			for i := range progress.N(100, o...) {
				if stop(i) {
					break
				}
			}
		}, 9, "10/100"},
		{"N complete", func(o []progress.Option, stop func(int) bool) {
			for i := range progress.N(100, o...) {
				if stop(i) {
					break
				}
			}
		}, -1, "100/100"},
		{"N empty", func(o []progress.Option, stop func(int) bool) {
			for range progress.N(0, o...) {
			}
		}, -1, "0/0"},
		{"Seq break", func(o []progress.Option, stop func(int) bool) {
			for i := range progress.Seq(upTo(100), 100, o...) {
				if stop(i) {
					break
				}
			}
		}, 9, "10/100"},
		{"Seq shorter than total", func(o []progress.Option, stop func(int) bool) {
			for range progress.Seq(upTo(2), 5, o...) {
			}
		}, -1, "2/5"},
		{"Seq complete", func(o []progress.Option, stop func(int) bool) {
			for range progress.Seq(upTo(5), 5, o...) {
			}
		}, -1, "5/5"},
		{"Seq unknown length", func(o []progress.Option, stop func(int) bool) {
			for range progress.Seq(upTo(3), -1, o...) {
			}
		}, -1, "3/-"},
		{"Spinner break", func(o []progress.Option, stop func(int) bool) {
			for i := range progress.Spinner(o...) {
				if stop(i) {
					break
				}
			}
		}, 4, "5/-"},
	}
	for _, c := range cases {
		for tname, topts := range throttles {
			t.Run(c.name+"/"+tname, func(t *testing.T) {
				var buf bytes.Buffer
				opts := append([]progress.Option{progress.WithWriter(&buf)}, topts...)
				c.run(opts, func(i int) bool { return i == c.stop })
				checkFinal(t, buf.String(), c.want)
			})
		}
	}
}

func TestFinalFrameOnPanic(t *testing.T) {
	for tname, topts := range throttles {
		t.Run(tname, func(t *testing.T) {
			var buf bytes.Buffer
			func() {
				defer func() {
					if r := recover(); r != "boom" {
						t.Fatalf("recovered %v, want the loop body's panic", r)
					}
				}()
				for i := range progress.N(10, append([]progress.Option{progress.WithWriter(&buf)}, topts...)...) {
					if i == 2 {
						panic("boom")
					}
				}
			}()
			checkFinal(t, buf.String(), "3/10")
		})
	}
}
