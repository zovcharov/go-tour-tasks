package task1

import "testing"

func TestSumTo(t *testing.T) {
	cases := []struct{ n, want int }{
		{5, 15},
		{1, 1},
		{0, 0},
		{-10, 0},
		{100, 5050},
	}
	for _, c := range cases {
		if got := SumTo(c.n); got != c.want {
			t.Errorf("SumTo(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
