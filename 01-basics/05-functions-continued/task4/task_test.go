package task4

import "testing"

func TestIsDivisible(t *testing.T) {
	cases := []struct {
		n, d int
		want bool
	}{
		{10, 2, true},
		{10, 3, false},
		{0, 5, true},
		{7, 0, false},
		{0, 0, false},
		{-9, 3, true},
		{9, -3, true},
		{-7, 3, false},
	}
	for _, c := range cases {
		if got := IsDivisible(c.n, c.d); got != c.want {
			t.Errorf("IsDivisible(%d, %d) = %v, want %v", c.n, c.d, got, c.want)
		}
	}
}

func TestIsMultipleOf3Or5(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{3, true},
		{5, true},
		{15, true},
		{7, false},
		{0, true},
		{-6, true},
		{-10, true},
		{-7, false},
	}
	for _, c := range cases {
		if got := IsMultipleOf3Or5(c.n); got != c.want {
			t.Errorf("IsMultipleOf3Or5(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
