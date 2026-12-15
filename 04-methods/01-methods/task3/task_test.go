package task3

import "testing"

func TestAreaPerimeter(t *testing.T) {
	r := Rect{3, 4}
	if got := r.Area(); got != 12 {
		t.Errorf("Area = %v", got)
	}
	if got := r.Perimeter(); got != 14 {
		t.Errorf("Perimeter = %v", got)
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
		if got := c.r.IsSquare(); got != c.want {
			t.Errorf("%v.IsSquare() = %v", c.r, got)
		}
	}
}

func TestScale(t *testing.T) {
	r := Rect{2, 3}
	got := r.Scale(2)
	if got != (Rect{4, 6}) {
		t.Errorf("Scale(2) = %v", got)
	}
	if got := r.Scale(0.5); got != (Rect{1, 1.5}) {
		t.Errorf("Scale(0.5) = %v", got)
	}
	if r != (Rect{2, 3}) {
		t.Error("Scale изменил оригинал")
	}
	// площадь масштабированного — в k^2 раз больше
	if got.Area() != r.Area()*4 {
		t.Errorf("площадь не масштабировалась квадратично")
	}
}
