package task3_test

import (
	"testing"

	"gotour/01-basics/03-exported-names/task3"
)

func TestAbsDiff(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{10, 3, 7},
		{3, 10, 7},
		{-5, 5, 10},
		{5, -5, 10},
		{0, 0, 0},
		{-7, -7, 0},
		{1000000, -1000000, 2000000},
	}
	for _, c := range cases {
		if got := task3.AbsDiff(c.a, c.b); got != c.want {
			t.Errorf("AbsDiff(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
