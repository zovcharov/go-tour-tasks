package task5

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestItemTotal(t *testing.T) {
	cases := []struct {
		price float64
		qty   int
		want  float64
	}{
		{100, 2, 200},
		{0, 5, 0},
		{99.9, 3, 299.7},
		{50, 0, 0},
	}
	for _, c := range cases {
		if got := ItemTotal(c.price, c.qty); !almostEqual(got, c.want) {
			t.Errorf("ItemTotal(%v, %d) = %v, want %v", c.price, c.qty, got, c.want)
		}
	}
}

func TestOrderTotal(t *testing.T) {
	cases := []struct {
		price    float64
		qty      int
		delivery float64
		want     float64
	}{
		{100, 2, 300, 500},
		{1000, 3, 300, 3000},  // ровно 3000 — доставка бесплатна
		{500, 6, 300, 3000},   // больше 3000 — доставка бесплатна
		{999.99, 3, 300, 3299.97},
		{0, 0, 300, 300},      // пустой заказ — только доставка
	}
	for _, c := range cases {
		got := OrderTotal(c.price, c.qty, c.delivery)
		if !almostEqual(got, c.want) {
			t.Errorf("OrderTotal(%v, %d, %v) = %v, want %v",
				c.price, c.qty, c.delivery, got, c.want)
		}
	}
}
