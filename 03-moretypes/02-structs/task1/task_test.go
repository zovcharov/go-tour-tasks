package task1

import "testing"

func TestManhattan(t *testing.T) {
	cases := []struct {
		p    Point
		want int
	}{
		{Point{3, 4}, 7},
		{Point{-3, -4}, 7},
		{Point{-3, 4}, 7},
		{Point{0, 0}, 0},
		{Point{0, 5}, 5},
		{Point{100, -100}, 200},
	}
	for _, c := range cases {
		if got := Manhattan(c.p); got != c.want {
			t.Errorf("Manhattan(%v) = %d, want %d", c.p, got, c.want)
		}
	}
}

func TestIsOrigin(t *testing.T) {
	cases := []struct {
		p    Point
		want bool
	}{
		{Point{0, 0}, true},
		{Point{1, 0}, false},
		{Point{0, 1}, false},
		{Point{-1, -1}, false},
	}
	for _, c := range cases {
		if got := IsOrigin(c.p); got != c.want {
			t.Errorf("IsOrigin(%v) = %v, want %v", c.p, got, c.want)
		}
	}
}
