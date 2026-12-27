package sequences

import (
	"testing"

	"github.com/t1sk3/eulerlib/v5/internal/testutil"
	"github.com/t1sk3/go-utils/core/pair"
	"github.com/t1sk3/go-utils/stream"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func TestFarey(t *testing.T) {
	for n := -1; n <= 40; n++ {
		var want []pair.Pair[int, int]
		if n >= 1 {
			want = append(want, pair.Of(0, 1))
			// Insert every reduced fraction in order: a/b < c/d iff ad < bc.
			for b := 1; b <= n; b++ {
				for a := 1; a <= b; a++ {
					if gcd(a, b) == 1 {
						want = append(want, pair.Of(a, b))
					}
				}
			}
			for i := 1; i < len(want); i++ {
				for j := i; j > 0 && want[j].First*want[j-1].Second < want[j-1].First*want[j].Second; j-- {
					want[j], want[j-1] = want[j-1], want[j]
				}
			}
		}
		got := stream.FromSeq2(Farey(n)).ToSlice()
		if len(got) != len(want) {
			t.Fatalf("Farey(%d) has %d terms, want %d", n, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("Farey(%d)[%d] = %v, want %v", n, i, got[i], want[i])
			}
		}
	}
	// Euler #72 (for a small bound): the length is 1 + Σ φ(k).
	if got := stream.FromSeq2(Farey(1000)).Count(); got != 304193 {
		t.Errorf("len(Farey(1000)) = %d, want 304193", got)
	}
	// Narrow types: the intermediate values reach 2n.
	a, b := stream.FromSeq2(Farey(int8(127))).ToSlice(), stream.FromSeq2(Farey(127)).ToSlice()
	if len(a) != len(b) {
		t.Fatalf("Farey[int8](127) has %d terms, want %d", len(a), len(b))
	}
	for i := range a {
		if int(a[i].First) != b[i].First || int(a[i].Second) != b[i].Second {
			t.Fatalf("Farey[int8](127)[%d] = %v, want %v", i, a[i], b[i])
		}
	}
	testutil.Reusable(t, stream.FromSeq2(Farey(12)).All(), -1)
	testutil.EarlyExit(t, stream.FromSeq2(Farey(12)).All(), 5)
}
