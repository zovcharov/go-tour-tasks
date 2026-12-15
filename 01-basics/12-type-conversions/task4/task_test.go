package task4

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestPercent(t *testing.T) {
	cases := []struct {
		part, total int
		want        float64
	}{
		{1, 2, 50},
		{1, 3, 100.0 / 3.0},
		{0, 100, 0},
		{5, 0, 0},
		{100, 100, 100},
		{-50, 100, -50},
		{3, 4, 75},
	}
	for _, c := range cases {
		if got := Percent(c.part, c.total); !almostEqual(got, c.want) {
			t.Errorf("Percent(%d, %d) = %v, want %v", c.part, c.total, got, c.want)
		}
	}
}

func TestPermille(t *testing.T) {
	cases := []struct {
		part, total int
		want        float64
	}{
		{1, 2, 500},
		{1, 8, 125},
		{0, 10, 0},
		{7, 0, 0},
	}
	for _, c := range cases {
		if got := Permille(c.part, c.total); !almostEqual(got, c.want) {
			t.Errorf("Permille(%d, %d) = %v, want %v", c.part, c.total, got, c.want)
		}
	}
}
