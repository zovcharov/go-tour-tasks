package task2

import "testing"

func TestMidpoint(t *testing.T) {
	cases := []struct{ p, q, want Point }{
		{Point{0, 0}, Point{4, 6}, Point{2, 3}},
		{Point{1, 1}, Point{2, 2}, Point{1, 1}},
		{Point{-2, -4}, Point{2, 4}, Point{0, 0}},
		{Point{5, 5}, Point{5, 5}, Point{5, 5}},
	}
	for _, c := range cases {
		if got := Midpoint(c.p, c.q); got != c.want {
			t.Errorf("Midpoint(%v, %v) = %v, want %v", c.p, c.q, got, c.want)
		}
	}
}

func TestDistanceSq(t *testing.T) {
	cases := []struct {
		p, q Point
		want int
	}{
		{Point{0, 0}, Point{3, 4}, 25},
		{Point{1, 1}, Point{1, 1}, 0},
		{Point{-1, -1}, Point{2, 3}, 25},
	}
	for _, c := range cases {
		if got := DistanceSq(c.p, c.q); got != c.want {
			t.Errorf("DistanceSq(%v, %v) = %d, want %d", c.p, c.q, got, c.want)
		}
	}
}
