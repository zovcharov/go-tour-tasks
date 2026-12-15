package task2

import "testing"

func TestReverseInt(t *testing.T) {
	cases := []struct{ n, want int }{
		{123, 321},
		{120, 21},
		{100, 1},
		{0, 0},
		{7, 7},
		{-123, -321},
		{-100, -1},
		{1001, 1001},
	}
	for _, c := range cases {
		if got := ReverseInt(c.n); got != c.want {
			t.Errorf("ReverseInt(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
