package task5

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestStats(t *testing.T) {
	cases := []struct{ a, b, sum, diff, prod float64 }{
		{3, 2, 5, 1, 6},
		{0, 0, 0, 0, 0},
		{-1, 1, 0, -2, -1},
		{2.5, 0.5, 3, 2, 1.25},
		{-4, -4, -8, 0, 16},
	}
	for _, c := range cases {
		sum, diff, prod := Stats(c.a, c.b)
		if !almostEqual(sum, c.sum) || !almostEqual(diff, c.diff) || !almostEqual(prod, c.prod) {
			t.Errorf("Stats(%v, %v) = (%v, %v, %v), want (%v, %v, %v)",
				c.a, c.b, sum, diff, prod, c.sum, c.diff, c.prod)
		}
	}
}
