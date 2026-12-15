package task1

import "testing"

func TestNewPoint(t *testing.T) {
	cases := []struct {
		x, y int
		want Point
	}{
		{1, 2, Point{1, 2}},
		{0, 0, Point{0, 0}},
		{-3, 7, Point{-3, 7}},
	}
	for _, c := range cases {
		if got := NewPoint(c.x, c.y); got != c.want {
			t.Errorf("NewPoint(%d, %d) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestOrigin(t *testing.T) {
	if got := Origin(); got != (Point{0, 0}) {
		t.Errorf("Origin() = %v, want {0 0}", got)
	}
}

func TestUnit(t *testing.T) {
	if got := Unit(); got != (Point{1, 1}) {
		t.Errorf("Unit() = %v, want {1 1}", got)
	}
}
