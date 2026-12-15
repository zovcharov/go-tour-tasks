package task3

import "testing"

func TestSquareIfSmall(t *testing.T) {
	cases := []struct {
		x    int
		want int
		ok   bool
	}{
		{0, 0, true},
		{10, 100, true},
		{100, 10000, true},
		{101, 0, false},
		{-50, 2500, true},
		{-101, 0, false},
		{1, 1, true},
	}
	for _, c := range cases {
		got, ok := SquareIfSmall(c.x)
		if got != c.want || ok != c.ok {
			t.Errorf("SquareIfSmall(%d) = (%d, %v), want (%d, %v)", c.x, got, ok, c.want, c.ok)
		}
	}
}
