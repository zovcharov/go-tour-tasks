package task2

import "testing"

func TestAbsDiff(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{10, 3, 7},
		{3, 10, 7},
		{0, 0, 0},
		{-5, 5, 10},
		{-5, -9, 4},
		{100, 0, 100},
	}
	for _, c := range cases {
		if got := AbsDiff(c.a, c.b); got != c.want {
			t.Errorf("AbsDiff(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
