package task1

import "testing"

func TestSign(t *testing.T) {
	cases := []struct{ x, want int }{
		{5, 1},
		{100, 1},
		{-5, -1},
		{-100, -1},
		{0, 0},
		{1, 1},
		{-1, -1},
	}
	for _, c := range cases {
		if got := Sign(c.x); got != c.want {
			t.Errorf("Sign(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}
