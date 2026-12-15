package task1

import "testing"

func TestSum3(t *testing.T) {
	cases := []struct{ a, b, c, want int }{
		{1, 2, 3, 6},
		{0, 0, 0, 0},
		{-1, -2, -3, -6},
		{100, 200, 300, 600},
		{-5, 5, 0, 0},
	}
	for _, c := range cases {
		if got := Sum3(c.a, c.b, c.c); got != c.want {
			t.Errorf("Sum3(%d, %d, %d) = %d, want %d", c.a, c.b, c.c, got, c.want)
		}
	}
}
