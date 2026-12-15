package task4

import "testing"

func TestSumDigits(t *testing.T) {
	cases := []struct{ n, want int }{
		{123, 6},
		{0, 0},
		{5, 5},
		{-505, 10},
		{999, 27},
		{100000, 1},
	}
	for _, c := range cases {
		if got := SumDigits(c.n); got != c.want {
			t.Errorf("SumDigits(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
