package task3

import "testing"

func TestPow(t *testing.T) {
	cases := []struct{ base, exp, want int }{
		{2, 10, 1024},
		{3, 3, 27},
		{5, 0, 1},
		{0, 0, 1},
		{0, 5, 0},
		{2, -1, 0},
		{1, 100, 1},
		{-2, 3, -8},
		{-2, 2, 4},
		{10, 6, 1000000},
	}
	for _, c := range cases {
		if got := Pow(c.base, c.exp); got != c.want {
			t.Errorf("Pow(%d, %d) = %d, want %d", c.base, c.exp, got, c.want)
		}
	}
}
