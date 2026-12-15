package task1

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestAvgInt(t *testing.T) {
	cases := []struct {
		a, b int
		want float64
	}{
		{1, 2, 1.5},
		{2, 4, 3},
		{-1, 0, -0.5},
		{0, 0, 0},
		{7, 8, 7.5},
		{-3, -4, -3.5},
	}
	for _, c := range cases {
		if got := AvgInt(c.a, c.b); !almostEqual(got, c.want) {
			t.Errorf("AvgInt(%d, %d) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
