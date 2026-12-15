package task3

import "testing"

func TestEvenOdd(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "even"},
		{2, "even"},
		{-2, "even"},
		{100, "even"},
		{1, "odd"},
		{-1, "odd"},
		{99, "odd"},
	}
	for _, c := range cases {
		if got := EvenOdd(c.n); got != c.want {
			t.Errorf("EvenOdd(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
