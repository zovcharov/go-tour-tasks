package task1

import "testing"

func TestAdd(t *testing.T) {
	cases := []struct{ p, q, want Point }{
		{Point{1, 2}, Point{3, 4}, Point{4, 6}},
		{Point{0, 0}, Point{5, -5}, Point{5, -5}},
		{Point{-1, -1}, Point{-1, -1}, Point{-2, -2}},
	}
	for _, c := range cases {
		if got := Add(c.p, c.q); got != c.want {
			t.Errorf("Add(%v, %v) = %v, want %v", c.p, c.q, got, c.want)
		}
	}
}

func TestSub(t *testing.T) {
	cases := []struct{ p, q, want Point }{
		{Point{3, 4}, Point{1, 2}, Point{2, 2}},
		{Point{0, 0}, Point{5, -5}, Point{-5, 5}},
	}
	for _, c := range cases {
		if got := Sub(c.p, c.q); got != c.want {
			t.Errorf("Sub(%v, %v) = %v, want %v", c.p, c.q, got, c.want)
		}
	}
}

func TestScale(t *testing.T) {
	cases := []struct {
		p    Point
		k    int
		want Point
	}{
		{Point{1, 2}, 3, Point{3, 6}},
		{Point{1, 2}, 0, Point{0, 0}},
		{Point{-2, 4}, -1, Point{2, -4}},
	}
	for _, c := range cases {
		if got := Scale(c.p, c.k); got != c.want {
			t.Errorf("Scale(%v, %d) = %v, want %v", c.p, c.k, got, c.want)
		}
	}
}
