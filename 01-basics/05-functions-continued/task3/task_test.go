package task3

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestLinear(t *testing.T) {
	cases := []struct{ x, k, b, want float64 }{
		{2, 3, 1, 7},
		{0, 5, -3, -3},
		{-2, 4, 4, -4},
		{1.5, 2, 0, 3},
	}
	for _, c := range cases {
		if got := Linear(c.x, c.k, c.b); !almostEqual(got, c.want) {
			t.Errorf("Linear(%v, %v, %v) = %v, want %v", c.x, c.k, c.b, got, c.want)
		}
	}
}

func TestQuadratic(t *testing.T) {
	cases := []struct{ x, a, b, c, want float64 }{
		{2, 1, 0, 0, 4},
		{0, 5, 3, 7, 7},
		{3, 2, -1, 4, 19},
		{-1, 1, 1, 1, 1},
		{0.5, 4, 0, 0, 1},
	}
	for _, c := range cases {
		if got := Quadratic(c.x, c.a, c.b, c.c); !almostEqual(got, c.want) {
			t.Errorf("Quadratic(%v, %v, %v, %v) = %v, want %v",
				c.x, c.a, c.b, c.c, got, c.want)
		}
	}
}
