package task4_test

import (
	"testing"

	"gotour/01-basics/01-package/task4"
)

func TestIsEven(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{0, true},
		{2, true},
		{-2, true},
		{100, true},
		{1, false},
		{-3, false},
		{99, false},
	}
	for _, c := range cases {
		if got := task4.IsEven(c.n); got != c.want {
			t.Errorf("IsEven(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestIsOdd(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{0, false},
		{2, false},
		{-2, false},
		{1, true},
		{-3, true},
		{99, true},
	}
	for _, c := range cases {
		if got := task4.IsOdd(c.n); got != c.want {
			t.Errorf("IsOdd(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestOddIsNotEven(t *testing.T) {
	for n := -10; n <= 10; n++ {
		if task4.IsEven(n) == task4.IsOdd(n) {
			t.Errorf("для n=%d IsEven и IsOdd дали одинаковый результат", n)
		}
	}
}
