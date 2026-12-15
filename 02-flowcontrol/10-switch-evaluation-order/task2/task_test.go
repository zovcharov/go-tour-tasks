package task2

import "testing"

func TestFirstMatch(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "fizzbuzz"},
		{15, "fizzbuzz"},
		{30, "fizzbuzz"},
		{3, "fizz"},
		{9, "fizz"},
		{5, "buzz"},
		{10, "buzz"},
		{7, "none"},
		{-15, "fizzbuzz"},
		{-3, "fizz"},
		{-5, "buzz"},
		{-7, "none"},
	}
	for _, c := range cases {
		if got := FirstMatch(c.n); got != c.want {
			t.Errorf("FirstMatch(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
