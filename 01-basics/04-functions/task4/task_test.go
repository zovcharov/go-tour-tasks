package task4

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestRectangleArea(t *testing.T) {
	cases := []struct{ w, h, want float64 }{
		{2, 3, 6},
		{0, 100, 0},
		{1.5, 2, 3},
		{0.1, 0.1, 0.01},
	}
	for _, c := range cases {
		if got := RectangleArea(c.w, c.h); !almostEqual(got, c.want) {
			t.Errorf("RectangleArea(%v, %v) = %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

func TestTriangleArea(t *testing.T) {
	cases := []struct{ base, h, want float64 }{
		{2, 3, 3},
		{1, 1, 0.5},
		{0, 10, 0},
		{10, 0.5, 2.5},
	}
	for _, c := range cases {
		if got := TriangleArea(c.base, c.h); !almostEqual(got, c.want) {
			t.Errorf("TriangleArea(%v, %v) = %v, want %v", c.base, c.h, got, c.want)
		}
	}
}
