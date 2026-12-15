package task2

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestNetPrice(t *testing.T) {
	cases := []struct{ price, rate, want float64 }{
		{100, 0.2, 120},
		{0, 0.2, 0},
		{99.99, 0.1, 109.989},
		{50, 0, 50},
		{200, 1, 400},
	}
	for _, c := range cases {
		if got := NetPrice(c.price, c.rate); !almostEqual(got, c.want) {
			t.Errorf("NetPrice(%v, %v) = %v, want %v", c.price, c.rate, got, c.want)
		}
	}
}
