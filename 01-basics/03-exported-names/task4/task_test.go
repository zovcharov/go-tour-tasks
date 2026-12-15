package task4_test

import (
	"testing"

	"gotour/01-basics/03-exported-names/task4"
)

func TestClamp(t *testing.T) {
	cases := []struct{ x, lo, hi, want int }{
		{5, 1, 10, 5},
		{-3, 1, 10, 1},
		{99, 1, 10, 10},
		{1, 1, 10, 1},
		{10, 1, 10, 10},
		{7, 7, 7, 7},
		{-100, -50, -10, -50},
		{0, -5, 5, 0},
	}
	for _, c := range cases {
		if got := task4.Clamp(c.x, c.lo, c.hi); got != c.want {
			t.Errorf("Clamp(%d, %d, %d) = %d, want %d", c.x, c.lo, c.hi, got, c.want)
		}
	}
}
