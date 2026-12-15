package task3

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestCircleParams(t *testing.T) {
	cases := []struct{ r, area, circ float64 }{
		{0, 0, 0},
		{1, math.Pi, 2 * math.Pi},
		{2, 4 * math.Pi, 4 * math.Pi},
		{10, 100 * math.Pi, 20 * math.Pi},
	}
	for _, c := range cases {
		area, circ := CircleParams(c.r)
		if !almostEqual(area, c.area) || !almostEqual(circ, c.circ) {
			t.Errorf("CircleParams(%v) = (%v, %v), want (%v, %v)",
				c.r, area, circ, c.area, c.circ)
		}
	}
}
