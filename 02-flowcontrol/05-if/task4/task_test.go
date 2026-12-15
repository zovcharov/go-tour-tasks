package task4

import "testing"

func TestCompare(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, -1},
		{2, 1, 1},
		{5, 5, 0},
		{0, 0, 0},
		{-1, 1, -1},
		{-1, -2, 1},
		{100, -100, 1},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
