package progress_test

import (
	"fmt"
	"io"

	"github.com/t1sk3/eulerlib/workbench/v2/progress"
	"github.com/t1sk3/go-utils/stream"
)

func ExampleStream() {
	const total = 1000 // known up front, so the bar shows a percentage
	squares := stream.Range(0, total).Map(func(i int) int { return i * i })
	fmt.Println(stream.Sum(progress.Stream(squares, total, progress.WithWriter(io.Discard))))
	// Output: 332833500
}

func ExampleN() {
	sum := 0
	for i := range progress.N(1000, progress.WithWriter(io.Discard)) {
		sum += i
	}
	fmt.Println(sum)
	// Output: 499500
}
