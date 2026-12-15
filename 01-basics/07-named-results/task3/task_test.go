package task3

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestRectProps(t *testing.T) {
	cases := []struct{ w, h, area, perim float64 }{
		{2, 3, 6, 10},
		{0, 5, 0, 10},
		{1, 1, 1, 4},
		{2.5, 4, 10, 13},
	}
	for _, c := range cases {
		area, perim := RectProps(c.w, c.h)
		if !almostEqual(area, c.area) || !almostEqual(perim, c.perim) {
			t.Errorf("RectProps(%v, %v) = (%v, %v), want (%v, %v)",
				c.w, c.h, area, perim, c.area, c.perim)
		}
	}
}
