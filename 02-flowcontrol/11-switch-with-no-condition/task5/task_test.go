package task5

import "testing"

func TestStars(t *testing.T) {
	cases := []struct {
		rating float64
		want   int
	}{
		{-1, 0},
		{0, 0},
		{0.99, 0},
		{1, 1},
		{1.5, 1},
		{2, 2},
		{3.7, 3},
		{4, 4},
		{4.99, 4},
		{5, 5},
		{10, 5},
	}
	for _, c := range cases {
		if got := Stars(c.rating); got != c.want {
			t.Errorf("Stars(%v) = %d, want %d", c.rating, got, c.want)
		}
	}
}
