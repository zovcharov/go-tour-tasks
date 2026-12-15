package task3

import "testing"

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{121, true},
		{1221, true},
		{123, false},
		{0, true},
		{7, true},
		{11, true},
		{10, false},
		{100, false},
		{-121, false},
		{-1, false},
		{9999, true},
	}
	for _, c := range cases {
		if got := IsPalindrome(c.n); got != c.want {
			t.Errorf("IsPalindrome(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
