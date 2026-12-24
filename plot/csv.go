package plot

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/t1sk3/go-utils/types/constraints"
)

// SaveCSV2D writes points to path as CSV — one row per point, columns
// "x,y,label" — for batch-processing elsewhere (a spreadsheet, pandas,
// another program). The label column is empty for points with no Label.
func SaveCSV2D[E constraints.Number](points []Point2D[E], path string) error {
	return writeCSV(path, []string{"x", "y", "label"}, len(points), func(i int) []string {
		p := points[i]
		return []string{formatNumber(p.X), formatNumber(p.Y), p.Label}
	})
}

// SaveCSV3D writes points to path as CSV — one row per point, columns
// "x,y,z,label" — for batch-processing elsewhere (a spreadsheet, pandas,
// another program). The label column is empty for points with no Label.
func SaveCSV3D[E constraints.Number](points []Point3D[E], path string) error {
	return writeCSV(path, []string{"x", "y", "z", "label"}, len(points), func(i int) []string {
		p := points[i]
		return []string{formatNumber(p.X), formatNumber(p.Y), formatNumber(p.Z), p.Label}
	})
}

// writeCSV creates path and writes header followed by row(0), ...,
// row(n-1). It returns the first error from creating, writing, flushing or
// closing the file.
func writeCSV(path string, header []string, n int, row func(i int) []string) (err error) {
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

	w := csv.NewWriter(f)
	if err := w.Write(header); err != nil {
		return err
	}
	for i := range n {
		if err := w.Write(row(i)); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// formatNumber renders n with Go's default numeric formatting. Unlike a
// float64 conversion, this keeps large integer types (e.g. int64) exact
// instead of losing precision above 2^53.
func formatNumber[E constraints.Number](n E) string {
	return fmt.Sprintf("%v", n)
}
