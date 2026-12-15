package task3

import "testing"

func TestTermsToReach(t *testing.T) {
	cases := []struct{ limit, want int }{
		{0, 0},
		{-5, 0},
		{1, 1},
		{2, 2},
		{3, 2},
		{4, 3},
		{6, 3},
		{10, 4},
		{100, 14}, // 1+...+14 = 105
	}
	for _, c := range cases {
		if got := TermsToReach(c.limit); got != c.want {
			t.Errorf("TermsToReach(%d) = %d, want %d", c.limit, got, c.want)
		}
	}
}
