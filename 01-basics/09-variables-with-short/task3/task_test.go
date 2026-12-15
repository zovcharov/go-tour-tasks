package task3

import "testing"

func TestAccumulate(t *testing.T) {
	cases := []struct{ a, b, c, want int }{
		{1, 2, 3, 6},
		{0, 0, 0, 0},
		{-1, 1, -1, -1},
		{10, -5, 2, 7},
	}
	for _, c := range cases {
		if got := Accumulate(c.a, c.b, c.c); got != c.want {
			t.Errorf("Accumulate(%d, %d, %d) = %d, want %d", c.a, c.b, c.c, got, c.want)
		}
	}
}
