package task5

import "testing"

func TestSplitRatio(t *testing.T) {
	cases := []struct{ total, parts, main, rest int }{
		{10, 3, 3, 1},
		{9, 3, 3, 0},
		{5, 0, 0, 5},
		{5, -2, 0, 5},
		{0, 4, 0, 0},
		{100, 7, 14, 2},
	}
	for _, c := range cases {
		main, rest := SplitRatio(c.total, c.parts)
		if main != c.main || rest != c.rest {
			t.Errorf("SplitRatio(%d, %d) = (%d, %d), want (%d, %d)",
				c.total, c.parts, main, rest, c.main, c.rest)
		}
	}
}
