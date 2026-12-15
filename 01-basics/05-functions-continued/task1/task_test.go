package task1

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestDistance(t *testing.T) {
	cases := []struct{ x1, y1, x2, y2, want float64 }{
		{0, 0, 3, 4, 5},
		{0, 0, 0, 0, 0},
		{1, 1, 1, 1, 0},
		{-1, -1, 2, 3, 5},
		{0, 0, 1, 1, math.Sqrt2},
		{5, 5, 0, 0, math.Sqrt(50)},
	}
	for _, c := range cases {
		if got := Distance(c.x1, c.y1, c.x2, c.y2); !almostEqual(got, c.want) {
			t.Errorf("Distance(%v, %v, %v, %v) = %v, want %v",
				c.x1, c.y1, c.x2, c.y2, got, c.want)
		}
	}
}
