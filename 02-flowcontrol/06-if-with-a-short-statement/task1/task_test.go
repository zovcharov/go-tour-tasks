package task1

import "testing"

func TestHalfIfEven(t *testing.T) {
	cases := []struct {
		n    int
		want int
		ok   bool
	}{
		{10, 5, true},
		{0, 0, true},
		{-8, -4, true},
		{7, 0, false},
		{-3, 0, false},
		{1, 0, false},
	}
	for _, c := range cases {
		got, ok := HalfIfEven(c.n)
		if got != c.want || ok != c.ok {
			t.Errorf("HalfIfEven(%d) = (%d, %v), want (%d, %v)", c.n, got, ok, c.want, c.ok)
		}
	}
}
