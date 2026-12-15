package task4

import "testing"

func TestFirstNonNegative(t *testing.T) {
	cases := []struct {
		a, b, c int
		want    int
		ok      bool
	}{
		{1, 2, 3, 1, true},
		{-1, 2, 3, 2, true},
		{-1, -2, 3, 3, true},
		{-1, -2, -3, 0, false},
		{0, -1, -1, 0, true},
		{-5, 0, 7, 0, true},
	}
	for _, c := range cases {
		got, ok := FirstNonNegative(c.a, c.b, c.c)
		if got != c.want || ok != c.ok {
			t.Errorf("FirstNonNegative(%d, %d, %d) = (%d, %v), want (%d, %v)",
				c.a, c.b, c.c, got, ok, c.want, c.ok)
		}
	}
}
