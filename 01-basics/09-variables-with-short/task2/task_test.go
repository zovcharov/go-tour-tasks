package task2

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestDiscountedPrice(t *testing.T) {
	cases := []struct{ price, pct, want float64 }{
		{100, 20, 80},
		{50, 0, 50},
		{200, 100, 0},
		{99.99, 10, 89.991},
		{0, 50, 0},
	}
	for _, c := range cases {
		if got := DiscountedPrice(c.price, c.pct); !almostEqual(got, c.want) {
			t.Errorf("DiscountedPrice(%v, %v) = %v, want %v", c.price, c.pct, got, c.want)
		}
	}
}
