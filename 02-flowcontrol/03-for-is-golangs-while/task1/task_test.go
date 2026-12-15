package task1

import "testing"

func TestCountDigits(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1},
		{5, 1},
		{9, 1},
		{10, 2},
		{99, 2},
		{100, 3},
		{120, 3},
		{-555, 3},
		{-1, 1},
		{1000000, 7},
	}
	for _, c := range cases {
		if got := CountDigits(c.n); got != c.want {
			t.Errorf("CountDigits(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
