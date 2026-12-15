package task1

import "testing"

func TestDouble(t *testing.T) {
	cases := []struct{ x, want int }{
		{2, 4},
		{0, 0},
		{-3, -6},
		{100, 200},
		{1, 2},
	}
	for _, c := range cases {
		if got := Double(c.x); got != c.want {
			t.Errorf("Double(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}
