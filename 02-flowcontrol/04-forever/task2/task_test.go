package task2

import "testing"

func TestISqrt(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 1},
		{4, 2},
		{15, 3},
		{16, 4},
		{17, 4},
		{99, 9},
		{100, 10},
		{-1, -1},
		{-100, -1},
	}
	for _, c := range cases {
		if got := ISqrt(c.n); got != c.want {
			t.Errorf("ISqrt(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestISqrtProperty(t *testing.T) {
	for n := 0; n < 5000; n++ {
		k := ISqrt(n)
		if k*k > n || (k+1)*(k+1) <= n {
			t.Errorf("ISqrt(%d) = %d — не максимальное k", n, k)
		}
	}
}
