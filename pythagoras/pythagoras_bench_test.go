package pythagoras

import (
	"testing"

	"github.com/t1sk3/go-utils/stream"
)

func BenchmarkPrimitiveTriplets(b *testing.B) {
	for b.Loop() {
		_ = stream.FromSeq(PrimitiveTriplets(100_000)).Count()
	}
}

func BenchmarkIsTriplet(b *testing.B) {
	for i := int64(0); b.Loop(); i++ {
		sinkBool = IsTriplet(3+i&1023, 4+i&1023, 5+i&1023)
	}
}

func TestIsTripletAllocs(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() { sinkBool = IsTriplet[int64](1<<40, 1<<41, 1<<42) }); n != 0 {
		t.Errorf("IsTriplet allocates %v times", n)
	}
}

var sinkBool bool
