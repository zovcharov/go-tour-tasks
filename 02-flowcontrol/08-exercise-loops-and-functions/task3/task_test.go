package task3

import "testing"

func TestIsPrime(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{-7, false},
		{0, false},
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{5, true},
		{9, false},
		{91, false},
		{97, true},
		{100, false},
		{7919, true},
		{7920, false},
	}
	for _, c := range cases {
		if got := IsPrime(c.n); got != c.want {
			t.Errorf("IsPrime(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestNextPrime(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 2},
		{1, 2},
		{2, 3},
		{10, 11},
		{11, 13},
		{90, 97},
		{96, 97},
	}
	for _, c := range cases {
		if got := NextPrime(c.n); got != c.want {
			t.Errorf("NextPrime(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
