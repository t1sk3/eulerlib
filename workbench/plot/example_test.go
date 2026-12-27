package plot_test

import (
	"fmt"
	"strings"

	"github.com/t1sk3/eulerlib/workbench/v2/plot"
	"github.com/t1sk3/go-utils/geometry/vector"
	"github.com/t1sk3/go-utils/stream"
)

func ExampleWriteScatter2D() {
	pts := plot.Points2D(stream.RangeClosed(1, 5).
		Map(func(n int) vector.Vec2[int] { return vector.Of2(n, n*n) }).All())
	var html strings.Builder
	err := plot.WriteScatter2D(&html, pts, plot.WithTitle("y = x^2"))
	fmt.Println(err, strings.Contains(html.String(), "y = x^2"))
	// Output: <nil> true
}
