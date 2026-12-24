package digits

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

func TestRotations(t *testing.T) {
	for _, c := range []struct {
		n    int
		want []int
	}{
		{197, []int{197, 971, 719}},
		{109, []int{109, 91, 910}},
		{7, []int{7}},
		{0, []int{0}},
		{-12, []int{12, 21}},
		{1000, []int{1000, 1, 10, 100}},
	} {
		if got := Rotations(c.n); !slices.Equal(got, c.want) {
			t.Errorf("Rotations(%d) = %v, want %v", c.n, got, c.want)
		}
	}
	for n := 1; n < 5000; n++ {
		s := strconv.Itoa(n)
		for i, r := range Rotations(n) {
			want, _ := strconv.Atoi(s[i:] + s[:i])
			if r != want {
				t.Fatalf("Rotations(%d)[%d] = %d, want %d", n, i, r, want)
			}
		}
	}
	if got := Rotations(uint64(math.MaxUint64)); len(got) != 20 || got[0] != math.MaxUint64 {
		t.Errorf("Rotations(MaxUint64) = %v", got)
	}
}

func TestSignatureIsPermutation(t *testing.T) {
	if Signature(1223) != [10]uint8{0, 1, 2, 1} || Signature(0) != [10]uint8{1} || Signature(-505) != [10]uint8{1, 0, 0, 0, 0, 2} {
		t.Error("Signature")
	}
	if got := Signature(int64(math.MinInt64)); got != [10]uint8{2, 0, 3, 3, 1, 2, 1, 3, 3, 1} { // 9223372036854775808
		t.Errorf("Signature(MinInt64) = %v", got)
	}
	if !IsPermutation(1487, 4817) || IsPermutation(1487, 4818) || IsPermutation(100, 10) || !IsPermutation(-21, 12) {
		t.Error("IsPermutation")
	}
	// Euler #52: the smallest x with x, 2x, ..., 6x made of the same digits.
	for x := 1; ; x++ {
		ok := true
		for k := 2; k <= 6 && ok; k++ {
			ok = IsPermutation(x, k*x)
		}
		if ok {
			if x != 142857 {
				t.Errorf("Euler #52 = %d", x)
			}
			break
		}
	}
}
