package task1

import "testing"

func TestHalves(t *testing.T) {
	cases := []struct{ n, a, b int }{
		{10, 5, 5},
		{7, 3, 4},
		{0, 0, 0},
		{-7, -3, -4},
		{1, 0, 1},
		{-1, 0, -1},
	}
	for _, c := range cases {
		a, b := Halves(c.n)
		if a != c.a || b != c.b {
			t.Errorf("Halves(%d) = (%d, %d), want (%d, %d)", c.n, a, b, c.a, c.b)
		}
	}
}

func TestHalvesSum(t *testing.T) {
	for n := -50; n <= 50; n++ {
		a, b := Halves(n)
		if a+b != n {
			t.Errorf("Halves(%d): %d + %d != %d", n, a, b, n)
		}
	}
}
