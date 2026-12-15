package task2

import "testing"

func TestMinMax(t *testing.T) {
	cases := []struct{ a, b, lo, hi int }{
		{3, 7, 3, 7},
		{7, 3, 3, 7},
		{5, 5, 5, 5},
		{-2, -9, -9, -2},
		{0, 0, 0, 0},
		{-100, 100, -100, 100},
	}
	for _, c := range cases {
		lo, hi := MinMax(c.a, c.b)
		if lo != c.lo || hi != c.hi {
			t.Errorf("MinMax(%d, %d) = (%d, %d), want (%d, %d)",
				c.a, c.b, lo, hi, c.lo, c.hi)
		}
	}
}
