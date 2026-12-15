package task2

import "testing"

func TestFactorial(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1},
		{1, 1},
		{2, 2},
		{3, 6},
		{5, 120},
		{10, 3628800},
		{-1, 0},
		{-100, 0},
	}
	for _, c := range cases {
		if got := Factorial(c.n); got != c.want {
			t.Errorf("Factorial(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
