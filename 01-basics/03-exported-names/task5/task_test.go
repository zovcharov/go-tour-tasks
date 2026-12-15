package task5_test

import (
	"math"
	"testing"

	"gotour/01-basics/03-exported-names/task5"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestAverage3(t *testing.T) {
	cases := []struct{ a, b, c, want float64 }{
		{1, 2, 3, 2},
		{0, 0, 0, 0},
		{-1, 0, 1, 0},
		{1, 1, 2, 4.0 / 3.0},
		{-3, -3, -3, -3},
		{0.1, 0.2, 0.3, 0.2},
	}
	for _, c := range cases {
		if got := task5.Average3(c.a, c.b, c.c); !almostEqual(got, c.want) {
			t.Errorf("Average3(%v, %v, %v) = %v, want %v", c.a, c.b, c.c, got, c.want)
		}
	}
}
