package digits

import (
	"math/bits"
	"strconv"
	"strings"
)

// LookAndSay returns the next term of the look-and-say sequence after s:
// each run of equal characters is replaced by its length and the
// character, so "1211" becomes "111221" (one 1, one 2, two 1s).
func LookAndSay(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		b.WriteString(strconv.Itoa(j - i))
		b.WriteByte(s[i])
		i = j
	}
	return b.String()
}

// ChampernowneDigit returns the n-th digit (counting from 1) after the
// decimal point of Champernowne's constant 0.123456789101112..., the
// positive integers written one after the other (Project Euler #40). It
// panics if n < 1.
func ChampernowneDigit(n int) int {
	if n < 1 {
		panic("digits: ChampernowneDigit needs n >= 1")
	}
	// Skip the blocks of 9 one-digit numbers, 90 two-digit numbers, ...
	rest := uint64(n) - 1 // 0-based offset into the current block
	width, count, first := uint64(1), uint64(9), uint64(1)
	for {
		hi, size := bits.Mul64(width, count)
		if hi != 0 || rest < size {
			break
		}
		rest -= size
		width++
		count *= 10
		first *= 10
	}
	num := first + rest/width
	for range width - 1 - rest%width {
		num /= 10
	}
	return int(num % 10)
}
