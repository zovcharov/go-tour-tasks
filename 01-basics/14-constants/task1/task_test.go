package task1

import (
	"math"
	"testing"
)

func TestPiValue(t *testing.T) {
	if got := PiValue(); got != math.Pi {
		t.Errorf("PiValue() = %v, want %v", got, math.Pi)
	}
}

func TestCircleArea(t *testing.T) {
	cases := []struct{ r, want float64 }{
		{0, 0},
		{1, math.Pi},
		{2, 4 * math.Pi},
		{10, 100 * math.Pi},
	}
	for _, c := range cases {
		if got := CircleArea(c.r); got != c.want {
			t.Errorf("CircleArea(%v) = %v, want %v", c.r, got, c.want)
		}
	}
}
