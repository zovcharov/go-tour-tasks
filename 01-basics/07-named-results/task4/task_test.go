package task4

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestTrio(t *testing.T) {
	cases := []struct{ x, y, z, min, max, avg float64 }{
		{1, 2, 3, 1, 3, 2},
		{3, 2, 1, 1, 3, 2},
		{0, 0, 0, 0, 0, 0},
		{-1, 0, 1, -1, 1, 0},
		{5, 5, 5, 5, 5, 5},
		{2, 2, 8, 2, 8, 4},
	}
	for _, c := range cases {
		min, max, avg := Trio(c.x, c.y, c.z)
		if !almostEqual(min, c.min) || !almostEqual(max, c.max) || !almostEqual(avg, c.avg) {
			t.Errorf("Trio(%v, %v, %v) = (%v, %v, %v), want (%v, %v, %v)",
				c.x, c.y, c.z, min, max, avg, c.min, c.max, c.avg)
		}
	}
}
