package digits

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestLookAndSay(t *testing.T) {
	s := "1"
	for _, want := range []string{"11", "21", "1211", "111221", "312211", "13112221"} {
		if s = LookAndSay(s); s != want {
			t.Fatalf("LookAndSay = %q, want %q", s, want)
		}
	}
	if LookAndSay("") != "" || LookAndSay("aaaaaaaaaaaa") != "12a" {
		t.Error("LookAndSay edge cases")
	}
}

func TestChampernowneDigit(t *testing.T) {
	var b strings.Builder
	for i := 1; b.Len() < 20000; i++ {
		b.WriteString(strconv.Itoa(i))
	}
	s := b.String()
	for n := 1; n <= 20000; n++ {
		if got := ChampernowneDigit(n); got != int(s[n-1]-'0') {
			t.Fatalf("ChampernowneDigit(%d) = %d, want %c", n, got, s[n-1])
		}
	}
	prod := 1
	for n := 1; n <= 1_000_000; n *= 10 {
		prod *= ChampernowneDigit(n)
	}
	if prod != 210 {
		t.Errorf("Euler #40 = %d", prod)
	}
	if d := ChampernowneDigit(math.MaxInt); d < 0 || d > 9 {
		t.Errorf("ChampernowneDigit(MaxInt) = %d", d)
	}
	defer func() {
		if recover() == nil {
			t.Error("ChampernowneDigit(0) should panic")
		}
	}()
	ChampernowneDigit(0)
}
