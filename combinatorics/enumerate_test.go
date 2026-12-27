package combinatorics

import (
	"slices"
	"testing"

	"github.com/t1sk3/eulerlib/v5/internal/testutil"
)

func TestKPermutations(t *testing.T) {
	got := KPermutationsStream([]string{"a", "b", "c"}, 2).ToSlice()
	want := [][]string{{"a", "b"}, {"a", "c"}, {"b", "a"}, {"b", "c"}, {"c", "a"}, {"c", "b"}}
	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("KPermutations = %v", got)
	}
	items := []int{3, 1, 4, 1, 5}
	for k := -1; k <= 6; k++ {
		all := KPermutationsStream(items, k).ToSlice()
		want := 0
		if k >= 0 && k <= 5 {
			want = 1
			for i := 0; i < k; i++ {
				want *= 5 - i
			}
		}
		if len(all) != want {
			t.Errorf("KPermutationsStream(5 items, %d): %d, want %d", k, len(all), want)
		}
		for _, p := range all {
			if len(p) != k {
				t.Fatalf("KPermutationsStream(%d) yielded %v", k, p)
			}
		}
	}
	// With k = n it is LexPermutations for distinct sorted items.
	a := KPermutationsStream([]int{1, 2, 3, 4}, 4).ToSlice()
	b := LexPermutationsStream([]int{1, 2, 3, 4}).ToSlice()
	if !slices.EqualFunc(a, b, slices.Equal[[]int]) {
		t.Error("KPermutationsStream(n, n) is not in lexicographic order")
	}
	if !slices.Equal(items, []int{3, 1, 4, 1, 5}) {
		t.Error("KPermutations modified its input")
	}
	testutil.Reusable(t, KPermutationsStream(items, 3), -1)
	testutil.EarlyExit(t, KPermutationsStream(items, 3), 7)
}

func TestCombinationsWithReplacement(t *testing.T) {
	got := CombinationsWithReplacementStream([]string{"a", "b"}, 2).ToSlice()
	if !slices.EqualFunc(got, [][]string{{"a", "a"}, {"a", "b"}, {"b", "b"}}, slices.Equal[[]string]) {
		t.Errorf("CombinationsWithReplacement = %v", got)
	}
	for n := 0; n <= 5; n++ {
		items := make([]int, n)
		for i := range items {
			items[i] = i
		}
		for k := -1; k <= 5; k++ {
			all := CombinationsWithReplacementStream(items, k).ToSlice()
			want := int64(0)
			switch {
			case k == 0:
				want = 1
			case k > 0 && n > 0:
				want = Binomial(n+k-1, k).Int64()
			}
			if int64(len(all)) != want {
				t.Errorf("CombinationsWithReplacementStream(%d items, %d): %d, want %d", n, k, len(all), want)
			}
			for i, c := range all {
				if !slices.IsSorted(c) || (i > 0 && slices.Compare(all[i-1], c) >= 0) {
					t.Fatalf("CombinationsWithReplacementStream(%d, %d) out of order at %v", n, k, c)
				}
			}
		}
	}
	testutil.Reusable(t, CombinationsWithReplacementStream([]int{1, 2, 3}, 3), -1)
	testutil.EarlyExit(t, CombinationsWithReplacementStream([]int{1, 2, 3}, 3), 4)
}

func TestPartitions(t *testing.T) {
	got := PartitionsStream(4).ToSlice()
	if !slices.EqualFunc(got, [][]int{{4}, {3, 1}, {2, 2}, {2, 1, 1}, {1, 1, 1, 1}}, slices.Equal[[]int]) {
		t.Errorf("PartitionsStream(4) = %v", got)
	}
	table := PartitionTable(30)
	for n := 0; n <= 30; n++ {
		count := 0
		var prev []int
		for p := range PartitionsStream(n).All() {
			sum := 0
			for i, v := range p {
				sum += v
				if v < 1 || (i > 0 && v > p[i-1]) {
					t.Fatalf("PartitionsStream(%d) yielded %v", n, p)
				}
			}
			if sum != n || (prev != nil && slices.Compare(prev, p) <= 0) {
				t.Fatalf("PartitionsStream(%d): %v after %v", n, p, prev)
			}
			prev = p
			count++
		}
		if int64(count) != table[n].Int64() {
			t.Errorf("PartitionsStream(%d): %d, want %s", n, count, table[n])
		}
	}
	if PartitionsStream(-1).Count() != 0 || len(PartitionsStream(0).ToSlice()[0]) != 0 {
		t.Error("Partitions edge cases")
	}
	testutil.Reusable(t, PartitionsStream(8), -1)
	testutil.EarlyExit(t, PartitionsStream(8), 5)
}
