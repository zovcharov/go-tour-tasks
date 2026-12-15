package task2

import "testing"

func TestMinMaxSum(t *testing.T) {
	cases := []struct{ a, b, min, max, sum int }{
		{3, 7, 3, 7, 10},
		{7, 3, 3, 7, 10},
		{0, 0, 0, 0, 0},
		{-5, 5, -5, 5, 0},
		{-9, -2, -9, -2, -11},
	}
	for _, c := range cases {
		min, max, sum := MinMaxSum(c.a, c.b)
		if min != c.min || max != c.max || sum != c.sum {
			t.Errorf("MinMaxSum(%d, %d) = (%d, %d, %d), want (%d, %d, %d)",
				c.a, c.b, min, max, sum, c.min, c.max, c.sum)
		}
	}
}
