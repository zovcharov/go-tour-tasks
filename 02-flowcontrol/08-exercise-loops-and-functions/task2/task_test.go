package task2

import "testing"

func TestPowFast(t *testing.T) {
	cases := []struct {
		base int
		exp  uint
		want int
	}{
		{2, 10, 1024},
		{3, 0, 1},
		{0, 0, 1},
		{0, 5, 0},
		{5, 3, 125},
		{-2, 3, -8},
		{-2, 4, 16},
		{1, 1000, 1},
		{10, 6, 1000000},
	}
	for _, c := range cases {
		if got := PowFast(c.base, c.exp); got != c.want {
			t.Errorf("PowFast(%d, %d) = %d, want %d", c.base, c.exp, got, c.want)
		}
	}
}

func TestPowFastMatchesSlow(t *testing.T) {
	slow := func(base int, exp uint) int {
		r := 1
		for i := uint(0); i < exp; i++ {
			r *= base
		}
		return r
	}
	for base := -5; base <= 5; base++ {
		for exp := uint(0); exp <= 8; exp++ {
			if got, want := PowFast(base, exp), slow(base, exp); got != want {
				t.Errorf("PowFast(%d, %d) = %d, want %d", base, exp, got, want)
			}
		}
	}
}
