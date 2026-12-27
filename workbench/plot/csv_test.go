package plot

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveCSV2D(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "points.csv")

	points := []Point2D[int]{
		{X: 1, Y: 2, Label: "A"},
		{X: -3, Y: 4},
	}
	if err := SaveCSV2D(path, points); err != nil {
		t.Fatalf("SaveCSV2D returned error: %v", err)
	}

	rows := readCSV(t, path)
	want := [][]string{
		{"x", "y", "label"},
		{"1", "2", "A"},
		{"-3", "4", ""},
	}
	assertRowsEqual(t, want, rows)
}

func TestSaveCSV3D(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "points.csv")

	points := []Point3D[float64]{
		{X: 1.5, Y: 2.5, Z: 3.5, Label: "A"},
		{X: 0, Y: 0, Z: 0},
	}
	if err := SaveCSV3D(path, points); err != nil {
		t.Fatalf("SaveCSV3D returned error: %v", err)
	}

	rows := readCSV(t, path)
	want := [][]string{
		{"x", "y", "z", "label"},
		{"1.5", "2.5", "3.5", "A"},
		{"0", "0", "0", ""},
	}
	assertRowsEqual(t, want, rows)
}

func TestSaveCSV2DLargeIntPrecision(t *testing.T) {
	// A float64 round-trip would lose precision here; formatNumber must
	// not go through float64 for integer types.
	dir := t.TempDir()
	path := filepath.Join(dir, "points.csv")

	const big int64 = 9007199254740993 // 2^53 + 1, not exactly representable as float64
	points := []Point2D[int64]{{X: big, Y: 1}}
	if err := SaveCSV2D(path, points); err != nil {
		t.Fatalf("SaveCSV2D returned error: %v", err)
	}

	rows := readCSV(t, path)
	if rows[1][0] != "9007199254740993" {
		t.Fatalf("got x = %q, want exact int64 value 9007199254740993", rows[1][0])
	}
}

func TestSaveCSV2DEmptyPoints(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "points.csv")

	if err := SaveCSV2D(path, []Point2D[int]{}); err != nil {
		t.Fatalf("SaveCSV2D returned error: %v", err)
	}
	rows := readCSV(t, path)
	assertRowsEqual(t, [][]string{{"x", "y", "label"}}, rows)
}

func TestSaveCSV2DInvalidPath(t *testing.T) {
	err := SaveCSV2D(filepath.Join(t.TempDir(), "missing-dir", "points.csv"), []Point2D[int]{{X: 1, Y: 1}})
	if err == nil {
		t.Fatalf("expected an error writing to a nonexistent directory")
	}
}

func TestSaveCSV3DInvalidPath(t *testing.T) {
	err := SaveCSV3D(filepath.Join(t.TempDir(), "missing-dir", "points.csv"), []Point3D[int]{{X: 1, Y: 1, Z: 1}})
	if err == nil {
		t.Fatalf("expected an error writing to a nonexistent directory")
	}
}

func TestWriteCSV(t *testing.T) {
	var b2, b3 strings.Builder
	if err := WriteCSV2D(&b2, []Point2D[int]{{X: 1, Y: 2, Label: "a,b"}}); err != nil {
		t.Fatalf("WriteCSV2D returned error: %v", err)
	}
	if want := "x,y,label\n1,2,\"a,b\"\n"; b2.String() != want {
		t.Errorf("WriteCSV2D wrote %q, want %q", b2.String(), want)
	}
	if err := WriteCSV3D(&b3, []Point3D[int]{{X: 1, Y: 2, Z: 3}}); err != nil {
		t.Fatalf("WriteCSV3D returned error: %v", err)
	}
	if want := "x,y,z,label\n1,2,3,\n"; b3.String() != want {
		t.Errorf("WriteCSV3D wrote %q, want %q", b3.String(), want)
	}
}

// Every writer must report an error from the io.Writer it is given.
func TestWritersReportWriteErrors(t *testing.T) {
	p2, p3 := []Point2D[int]{{X: 1, Y: 2}}, []Point3D[int]{{X: 1, Y: 2, Z: 3}}
	for name, err := range map[string]error{
		"WriteCSV2D":     WriteCSV2D(failingWriter{}, p2),
		"WriteCSV3D":     WriteCSV3D(failingWriter{}, p3),
		"WriteScatter2D": WriteScatter2D(failingWriter{}, p2),
		"WriteScatter3D": WriteScatter3D(failingWriter{}, p3),
	} {
		if !errors.Is(err, errWrite) {
			t.Errorf("%s error = %v, want %v", name, err, errWrite)
		}
	}
}

var errWrite = errors.New("write failed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open %s: %v", path, err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("failed to parse CSV: %v", err)
	}
	return rows
}

func assertRowsEqual(t *testing.T, want, got [][]string) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("got %d rows, want %d (got=%v)", len(got), len(want), got)
	}
	for i := range want {
		if len(want[i]) != len(got[i]) {
			t.Fatalf("row %d: got %v, want %v", i, got[i], want[i])
		}
		for j := range want[i] {
			if want[i][j] != got[i][j] {
				t.Fatalf("row %d col %d: got %q, want %q", i, j, got[i][j], want[i][j])
			}
		}
	}
}
