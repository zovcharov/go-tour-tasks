package task2

import "testing"

func TestCollatzSteps(t *testing.T) {
	cases := []struct{ n, want int }{
		{1, 0},
		{2, 1},
		{3, 7},
		{6, 8},
		{27, 111},
		{0, -1},
		{-5, -1},
	}
	for _, c := range cases {
		if got := CollatzSteps(c.n); got != c.want {
			t.Errorf("CollatzSteps(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
