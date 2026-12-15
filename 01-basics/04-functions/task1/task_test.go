package task1

import "testing"

func TestAdd(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 5},
		{0, 0, 0},
		{-1, 1, 0},
		{-5, -5, -10},
	}
	for _, c := range cases {
		if got := Add(c.a, c.b); got != c.want {
			t.Errorf("Add(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestSub(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{5, 3, 2},
		{3, 5, -2},
		{0, 0, 0},
		{-1, -1, 0},
	}
	for _, c := range cases {
		if got := Sub(c.a, c.b); got != c.want {
			t.Errorf("Sub(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
