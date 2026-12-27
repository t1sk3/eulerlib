package combinatorics

import (
	"slices"
	"testing"

	"github.com/t1sk3/eulerlib/v5/internal/testutil"
	"github.com/t1sk3/go-utils/stream"
)

func TestKPermutations(t *testing.T) {
	got := slices.Collect(KPermutations([]string{"a", "b", "c"}, 2))
	want := [][]string{{"a", "b"}, {"a", "c"}, {"b", "a"}, {"b", "c"}, {"c", "a"}, {"c", "b"}}
	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("KPermutations = %v", got)
	}
	items := []int{3, 1, 4, 1, 5}
	for k := -1; k <= 6; k++ {
		all := slices.Collect(KPermutations(items, k))
		want := 0
		if k >= 0 && k <= 5 {
			want = 1
			for i := 0; i < k; i++ {
				want *= 5 - i
			}
		}
		if len(all) != want {
			t.Errorf("KPermutations(5 items, %d): %d, want %d", k, len(all), want)
		}
		for _, p := range all {
			if len(p) != k {
				t.Fatalf("KPermutations(%d) yielded %v", k, p)
			}
		}
	}
	// With k = n it is LexPermutations for distinct sorted items.
	a := slices.Collect(KPermutations([]int{1, 2, 3, 4}, 4))
	b := slices.Collect(LexPermutations([]int{1, 2, 3, 4}))
	if !slices.EqualFunc(a, b, slices.Equal[[]int]) {
		t.Error("KPermutations(n, n) is not in lexicographic order")
	}
	if !slices.Equal(items, []int{3, 1, 4, 1, 5}) {
		t.Error("KPermutations modified its input")
	}
	testutil.Reusable(t, KPermutations(items, 3), -1)
	testutil.EarlyExit(t, KPermutations(items, 3), 7)
}

func TestCombinationsWithReplacement(t *testing.T) {
	got := slices.Collect(CombinationsWithReplacement([]string{"a", "b"}, 2))
	if !slices.EqualFunc(got, [][]string{{"a", "a"}, {"a", "b"}, {"b", "b"}}, slices.Equal[[]string]) {
		t.Errorf("CombinationsWithReplacement = %v", got)
	}
	for n := 0; n <= 5; n++ {
		items := make([]int, n)
		for i := range items {
			items[i] = i
		}
		for k := -1; k <= 5; k++ {
			all := slices.Collect(CombinationsWithReplacement(items, k))
			want := int64(0)
			switch {
			case k == 0:
				want = 1
			case k > 0 && n > 0:
				want = Binomial(n+k-1, k).Int64()
			}
			if int64(len(all)) != want {
				t.Errorf("CombinationsWithReplacement(%d items, %d): %d, want %d", n, k, len(all), want)
			}
			for i, c := range all {
				if !slices.IsSorted(c) || (i > 0 && slices.Compare(all[i-1], c) >= 0) {
					t.Fatalf("CombinationsWithReplacement(%d, %d) out of order at %v", n, k, c)
				}
			}
		}
	}
	testutil.Reusable(t, CombinationsWithReplacement([]int{1, 2, 3}, 3), -1)
	testutil.EarlyExit(t, CombinationsWithReplacement([]int{1, 2, 3}, 3), 4)
}

func TestPartitions(t *testing.T) {
	got := slices.Collect(Partitions(4))
	if !slices.EqualFunc(got, [][]int{{4}, {3, 1}, {2, 2}, {2, 1, 1}, {1, 1, 1, 1}}, slices.Equal[[]int]) {
		t.Errorf("Partitions(4) = %v", got)
	}
	table := PartitionTable(30)
	for n := 0; n <= 30; n++ {
		count := 0
		var prev []int
		for p := range Partitions(n) {
			sum := 0
			for i, v := range p {
				sum += v
				if v < 1 || (i > 0 && v > p[i-1]) {
					t.Fatalf("Partitions(%d) yielded %v", n, p)
				}
			}
			if sum != n || (prev != nil && slices.Compare(prev, p) <= 0) {
				t.Fatalf("Partitions(%d): %v after %v", n, p, prev)
			}
			prev = p
			count++
		}
		if int64(count) != table[n].Int64() {
			t.Errorf("Partitions(%d): %d, want %s", n, count, table[n])
		}
	}
	if stream.FromSeq(Partitions(-1)).Count() != 0 || len(slices.Collect(Partitions(0))[0]) != 0 {
		t.Error("Partitions edge cases")
	}
	testutil.Reusable(t, Partitions(8), -1)
	testutil.EarlyExit(t, Partitions(8), 5)
}
