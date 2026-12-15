package task3_test

import (
	"testing"

	"gotour/01-basics/01-package/task3"
)

func TestAdd(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, 3},
		{0, 0, 0},
		{-5, 5, 0},
		{-3, -7, -10},
		{1000000, 234567, 1234567},
	}
	for _, c := range cases {
		if got := task3.Add(c.a, c.b); got != c.want {
			t.Errorf("Add(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestSub(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{5, 3, 2},
		{3, 5, -2},
		{0, 0, 0},
		{-5, -5, 0},
		{-2, 8, -10},
	}
	for _, c := range cases {
		if got := task3.Sub(c.a, c.b); got != c.want {
			t.Errorf("Sub(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestMul(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{3, 4, 12},
		{0, 100, 0},
		{-3, 4, -12},
		{-3, -4, 12},
		{1, 1, 1},
	}
	for _, c := range cases {
		if got := task3.Mul(c.a, c.b); got != c.want {
			t.Errorf("Mul(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
