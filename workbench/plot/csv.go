package plot

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"

	"github.com/t1sk3/go-utils/core/constraints"
)

// WriteCSV2D writes points to w as CSV — a header and one row per point,
// columns "x,y,label" — for batch-processing elsewhere (a spreadsheet,
// pandas, another program). The label column is empty for points with no
// Label.
func WriteCSV2D[E constraints.Number](w io.Writer, points []Point2D[E]) error {
	return writeCSV(w, []string{"x", "y", "label"}, len(points), func(i int) []string {
		p := points[i]
		return []string{formatNumber(p.X), formatNumber(p.Y), p.Label}
	})
}

// WriteCSV3D is WriteCSV2D for 3D points, with columns "x,y,z,label".
func WriteCSV3D[E constraints.Number](w io.Writer, points []Point3D[E]) error {
	return writeCSV(w, []string{"x", "y", "z", "label"}, len(points), func(i int) []string {
		p := points[i]
		return []string{formatNumber(p.X), formatNumber(p.Y), formatNumber(p.Z), p.Label}
	})
}

// SaveCSV2D is WriteCSV2D into the file at path, which it creates or
// truncates.
func SaveCSV2D[E constraints.Number](path string, points []Point2D[E]) error {
	return createFile(path, func(w io.Writer) error { return WriteCSV2D(w, points) })
}

// SaveCSV3D is WriteCSV3D into the file at path, which it creates or
// truncates.
func SaveCSV3D[E constraints.Number](path string, points []Point3D[E]) error {
	return createFile(path, func(w io.Writer) error { return WriteCSV3D(w, points) })
}

// createFile creates path and passes it to write, so the output goes to
// disk without being held in memory. It returns the first error from
// creating, writing or closing the file.
func createFile(path string, write func(io.Writer) error) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	// A failed Close can mean the data never reached the disk.
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return write(f)
}

// writeCSV writes header followed by row(0), ..., row(n-1) to w.
func writeCSV(w io.Writer, header []string, n int, row func(i int) []string) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(header); err != nil {
		return err
	}
	for i := range n {
		if err := cw.Write(row(i)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// formatNumber renders n with Go's default numeric formatting. Unlike a
// float64 conversion, this keeps large integer types (e.g. int64) exact
// instead of losing precision above 2^53.
func formatNumber[E constraints.Number](n E) string {
	return fmt.Sprintf("%v", n)
}
