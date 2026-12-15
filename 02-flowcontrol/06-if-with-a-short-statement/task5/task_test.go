package task5

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestPriceWithDiscount(t *testing.T) {
	cases := []struct {
		price float64
		qty   int
		want  float64
	}{
		{100, 10, 1000},
		{100, 60, 5400},
		{5000, 1, 5000},   // ровно 5000 — без скидки
		{5000, 2, 9000},
		{0, 100, 0},
		{50.5, 100, 4545},
	}
	for _, c := range cases {
		if got := PriceWithDiscount(c.price, c.qty); !almostEqual(got, c.want) {
			t.Errorf("PriceWithDiscount(%v, %d) = %v, want %v", c.price, c.qty, got, c.want)
		}
	}
}
