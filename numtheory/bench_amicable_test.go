package numtheory

import "testing"

func BenchmarkIsAmicable(b *testing.B) {
	for i := 0; b.Loop(); i++ {
		sinkAmicable = IsAmicable(220 + i%10000)
	}
}

var sinkAmicable bool
