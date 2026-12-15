package task5

import "testing"

func TestIncByte(t *testing.T) {
	cases := []struct{ b, want byte }{
		{0, 1},
		{1, 2},
		{254, 255},
		{255, 0},
	}
	for _, c := range cases {
		if got := IncByte(c.b); got != c.want {
			t.Errorf("IncByte(%d) = %d, want %d", c.b, got, c.want)
		}
	}
}

func TestAddBytes(t *testing.T) {
	cases := []struct{ a, b, want byte }{
		{1, 2, 3},
		{255, 0, 255},
		{255, 1, 0},
		{200, 100, 44},
		{128, 128, 0},
	}
	for _, c := range cases {
		if got := AddBytes(c.a, c.b); got != c.want {
			t.Errorf("AddBytes(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestFitsByte(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{0, true},
		{255, true},
		{128, true},
		{256, false},
		{-1, false},
		{1000, false},
	}
	for _, c := range cases {
		if got := FitsByte(c.n); got != c.want {
			t.Errorf("FitsByte(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
