package task3

import "testing"

func TestDeliveryCost(t *testing.T) {
	cases := []struct {
		weight float64
		want   float64
	}{
		{0, 0},
		{-5, 0},
		{0.5, 100},
		{1, 100},
		{1.5, 250},
		{5, 250},
		{10, 500},
		{20, 500},
		{21, 600},
		{22.5, 800},
		{20.1, 600},
	}
	for _, c := range cases {
		if got := DeliveryCost(c.weight); got != c.want {
			t.Errorf("DeliveryCost(%v) = %v, want %v", c.weight, got, c.want)
		}
	}
}
