package task1_test

import (
	"testing"

	"gotour/01-basics/03-exported-names/task1"
)

func TestMax(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, 2},
		{2, 1, 2},
		{-1, -2, -1},
		{0, 0, 0},
		{100, -100, 100},
	}
	for _, c := range cases {
		if got := task1.Max(c.a, c.b); got != c.want {
			t.Errorf("Max(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestMin(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, 1},
		{2, 1, 1},
		{-1, -2, -2},
		{0, 0, 0},
		{100, -100, -100},
	}
	for _, c := range cases {
		if got := task1.Min(c.a, c.b); got != c.want {
			t.Errorf("Min(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
