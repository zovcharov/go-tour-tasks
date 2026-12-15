package task1

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestHypotenuse(t *testing.T) {
	cases := []struct{ a, b, want float64 }{
		{3, 4, 5},
		{0, 0, 0},
		{0, 7, 7},
		{1, 1, math.Sqrt2},
		{-3, 4, 5},
		{6, 8, 10},
	}
	for _, c := range cases {
		if got := Hypotenuse(c.a, c.b); !almostEqual(got, c.want) {
			t.Errorf("Hypotenuse(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
