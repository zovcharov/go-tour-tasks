package task1

import (
	"math"
	"testing"
)

func TestSqrt(t *testing.T) {
	cases := []struct{ x, want float64 }{
		{0, 0},
		{1, 1},
		{4, 2},
		{9, 3},
		{2, math.Sqrt2},
		{100, 10},
		{0.25, 0.5},
		{-4, 0},
	}
	for _, c := range cases {
		if got := Sqrt(c.x); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Sqrt(%v) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestSqrtMatchesMath(t *testing.T) {
	for _, x := range []float64{0.5, 2, 3, 17, 12345.678} {
		got, want := Sqrt(x), math.Sqrt(x)
		if math.Abs(got-want) > 1e-9*math.Max(1, want) {
			t.Errorf("Sqrt(%v) = %v, math.Sqrt = %v", x, got, want)
		}
	}
}
