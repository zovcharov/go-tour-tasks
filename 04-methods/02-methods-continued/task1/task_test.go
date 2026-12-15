package task1

import "testing"

func TestAbs(t *testing.T) {
	cases := []struct {
		f    MyFloat
		want MyFloat
	}{
		{-3.5, 3.5},
		{3.5, 3.5},
		{0, 0},
		{-0.001, 0.001},
	}
	for _, c := range cases {
		if got := c.f.Abs(); got != c.want {
			t.Errorf("(%v).Abs() = %v, want %v", c.f, got, c.want)
		}
	}
}

func TestSquare(t *testing.T) {
	cases := []struct {
		f    MyFloat
		want MyFloat
	}{
		{3, 9},
		{-3, 9},
		{0, 0},
		{0.5, 0.25},
	}
	for _, c := range cases {
		if got := c.f.Square(); got != c.want {
			t.Errorf("(%v).Square() = %v, want %v", c.f, got, c.want)
		}
	}
}

func TestIsNegative(t *testing.T) {
	cases := []struct {
		f    MyFloat
		want bool
	}{
		{-1, true},
		{1, false},
		{0, false},
	}
	for _, c := range cases {
		if got := c.f.IsNegative(); got != c.want {
			t.Errorf("(%v).IsNegative() = %v", c.f, got)
		}
	}
}
