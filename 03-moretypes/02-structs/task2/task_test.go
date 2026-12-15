package task2

import "testing"

func TestArea(t *testing.T) {
	cases := []struct {
		r    Rect
		want float64
	}{
		{Rect{2, 3}, 6},
		{Rect{0, 100}, 0},
		{Rect{1.5, 2}, 3},
	}
	for _, c := range cases {
		if got := Area(c.r); got != c.want {
			t.Errorf("Area(%v) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestPerimeter(t *testing.T) {
	cases := []struct {
		r    Rect
		want float64
	}{
		{Rect{2, 3}, 10},
		{Rect{1, 1}, 4},
		{Rect{0, 5}, 10},
	}
	for _, c := range cases {
		if got := Perimeter(c.r); got != c.want {
			t.Errorf("Perimeter(%v) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestIsSquare(t *testing.T) {
	cases := []struct {
		r    Rect
		want bool
	}{
		{Rect{2, 2}, true},
		{Rect{2, 3}, false},
		{Rect{0, 0}, true},
	}
	for _, c := range cases {
		if got := IsSquare(c.r); got != c.want {
			t.Errorf("IsSquare(%v) = %v, want %v", c.r, got, c.want)
		}
	}
}
