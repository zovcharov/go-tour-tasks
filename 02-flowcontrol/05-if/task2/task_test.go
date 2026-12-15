package task2

import "testing"

func TestAbs(t *testing.T) {
	cases := []struct{ x, want int }{
		{5, 5},
		{-5, 5},
		{0, 0},
		{100, 100},
		{-100, 100},
		{1, 1},
		{-1, 1},
	}
	for _, c := range cases {
		if got := Abs(c.x); got != c.want {
			t.Errorf("Abs(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}
