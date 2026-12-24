package memo

import "testing"

var sinkInt int

func BenchmarkMemoizeHit(b *testing.B) {
	f := Memoize(func(n int) int { return n * n })
	for i := range 1024 {
		f(i)
	}
	for i := 0; b.Loop(); i++ {
		sinkInt = f(i & 1023)
	}
}

func BenchmarkMemoizeWithClearHit(b *testing.B) {
	f, _ := MemoizeWithClear(func(n int) int { return n * n })
	for i := range 1024 {
		f(i)
	}
	for i := 0; b.Loop(); i++ {
		sinkInt = f(i & 1023)
	}
}

func BenchmarkMemoizeMiss(b *testing.B) {
	for b.Loop() {
		f := Memoize(func(n int) int { return n * n })
		for i := range 256 {
			sinkInt = f(i)
		}
	}
}
