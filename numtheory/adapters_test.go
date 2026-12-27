package numtheory

import (
	"math/big"

	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/core/optional"
	"github.com/t1sk3/go-utils/core/pair"
)

// These adapters turn multi-value results into one comparable value, which
// keeps table-driven assertions short.

func crtPair[E constraints.Signed](remainders, moduli []E) optional.Optional[pair.Pair[E, E]] {
	x, m, ok := CRT(remainders, moduli)
	return optional.OfOk(pair.Of(x, m), ok)
}

func twoSquares[E constraints.Integer](n E) optional.Optional[pair.Pair[E, E]] {
	a, b, ok := SumOfTwoSquares(n)
	return optional.OfOk(pair.Of(a, b), ok)
}

func pellPair[E constraints.Integer](d E) optional.Optional[pair.Pair[*big.Int, *big.Int]] {
	x, y, ok := Pell(d)
	return optional.OfOk(pair.Of(x, y), ok)
}

func factorizeBig(n *big.Int) []pair.Pair[*big.Int, int] {
	out := []pair.Pair[*big.Int, int]{}
	for p, e := range FactorsBig(n) {
		out = append(out, pair.Of(p, e))
	}
	return out
}
