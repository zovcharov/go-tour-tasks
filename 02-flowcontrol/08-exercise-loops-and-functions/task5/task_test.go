package task5

import "testing"

func TestSumProperDivisors(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{1, 0},
		{6, 6},
		{12, 16},
		{28, 28},
		{100, 117},
	}
	for _, c := range cases {
		if got := SumProperDivisors(c.n); got != c.want {
			t.Errorf("SumProperDivisors(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestIsPerfect(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{0, false},
		{1, false},
		{6, true},
		{12, false},
		{28, true},
		{496, true},
		{8128, true},
		{100, false},
	}
	for _, c := range cases {
		if got := IsPerfect(c.n); got != c.want {
			t.Errorf("IsPerfect(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
