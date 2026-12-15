package task5

import "testing"

func TestScale(t *testing.T) {
	r := Rect{2, 3}
	Scale(&r, 2)
	if r.W != 4 || r.H != 6 {
		t.Errorf("Scale(2): %v", r)
	}
	Scale(&r, 0)
	if r.W != 0 || r.H != 0 {
		t.Errorf("Scale(0): %v", r)
	}
	Scale(nil, 2)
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
		r := c.r
		if got := IsSquare(&r); got != c.want {
			t.Errorf("IsSquare(%v) = %v, want %v", c.r, got, c.want)
		}
	}
	if IsSquare(nil) {
		t.Error("IsSquare(nil) = true, want false")
	}
}

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want Rect }{
		{Rect{3, 2}, Rect{3, 2}},
		{Rect{2, 3}, Rect{3, 2}},
		{Rect{5, 5}, Rect{5, 5}},
	}
	for _, c := range cases {
		r := c.in
		Normalize(&r)
		if r != c.want {
			t.Errorf("Normalize(%v) = %v, want %v", c.in, r, c.want)
		}
	}
	Normalize(nil)
}
