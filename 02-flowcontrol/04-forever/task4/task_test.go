package task4

import "testing"

func TestLastFibUpTo(t *testing.T) {
	cases := []struct{ limit, want int }{
		{-1, 0},
		{0, 0},
		{1, 1},
		{2, 2},
		{4, 3},
		{5, 5},
		{10, 8},
		{12, 8},
		{13, 13},
		{100, 89},
	}
	for _, c := range cases {
		if got := LastFibUpTo(c.limit); got != c.want {
			t.Errorf("LastFibUpTo(%d) = %d, want %d", c.limit, got, c.want)
		}
	}
}
