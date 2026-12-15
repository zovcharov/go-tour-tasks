package task1

import "testing"

func TestNextPow2(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1},
		{1, 2},
		{2, 4},
		{3, 4},
		{1023, 1024},
		{1024, 2048},
		{1000000, 1048576},
	}
	for _, c := range cases {
		if got := NextPow2(c.n); got != c.want {
			t.Errorf("NextPow2(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestNextPow2Property(t *testing.T) {
	for n := 0; n < 10000; n++ {
		got := NextPow2(n)
		if got <= n || got/2 > n {
			t.Errorf("NextPow2(%d) = %d — не является наименьшей степенью двойки > n", n, got)
		}
	}
}
