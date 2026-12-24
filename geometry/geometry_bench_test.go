package geometry

import (
	"testing"

	"github.com/t1sk3/go-utils/geometry/vector"
)

var sinkBool bool

func BenchmarkAreColinear(b *testing.B) {
	p1, p2, p3 := vector.Of2[int64](3, 4), vector.Of2[int64](1000, 2000), vector.Of2[int64](-7, 9)
	for b.Loop() {
		sinkBool = AreColinear(p1, p2, p3)
	}
}

func TestAreColinearAllocs(t *testing.T) {
	p1, p2, p3 := vector.Of2[int64](3, 4), vector.Of2[int64](1000, 2000), vector.Of2[int64](-7, 9)
	if n := testing.AllocsPerRun(100, func() { sinkBool = AreColinear(p1, p2, p3) }); n != 0 {
		t.Errorf("AreColinear allocates %v times", n)
	}
}
