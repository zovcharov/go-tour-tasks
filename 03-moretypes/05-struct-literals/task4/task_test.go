package task4

import "testing"

func TestNewRect(t *testing.T) {
	cases := []struct{ w, h float64; want Rect }{
		{2, 3, Rect{2, 3}},
		{0, 0, Rect{0, 0}},
		{-1, 5, Rect{0, 5}},
		{5, -1, Rect{5, 0}},
		{-1, -1, Rect{0, 0}},
	}
	for _, c := range cases {
		if got := NewRect(c.w, c.h); got != c.want {
			t.Errorf("NewRect(%v, %v) = %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

func TestSquare(t *testing.T) {
	cases := []struct {
		side float64
		want Rect
	}{
		{3, Rect{3, 3}},
		{0, Rect{0, 0}},
		{-2, Rect{0, 0}},
	}
	for _, c := range cases {
		if got := Square(c.side); got != c.want {
			t.Errorf("Square(%v) = %v, want %v", c.side, got, c.want)
		}
	}
}
