package task2

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestCircleArea(t *testing.T) {
	cases := []struct{ r, want float64 }{
		{0, 0},
		{1, math.Pi},
		{2, 4 * math.Pi},
		{10, 100 * math.Pi},
	}
	for _, c := range cases {
		if got := CircleArea(c.r); !almostEqual(got, c.want) {
			t.Errorf("CircleArea(%v) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestCircleCircumference(t *testing.T) {
	cases := []struct{ r, want float64 }{
		{0, 0},
		{1, 2 * math.Pi},
		{5, 10 * math.Pi},
	}
	for _, c := range cases {
		if got := CircleCircumference(c.r); !almostEqual(got, c.want) {
			t.Errorf("CircleCircumference(%v) = %v, want %v", c.r, got, c.want)
		}
	}
}
