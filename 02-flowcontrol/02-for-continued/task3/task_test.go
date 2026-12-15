package task3

import "testing"

func TestDigitalRoot(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{5, 5},
		{9, 9},
		{10, 1},
		{9875, 2},
		{99999, 9},
		{123456789, 9},
		{-5, -1},
		{-9875, -1},
	}
	for _, c := range cases {
		if got := DigitalRoot(c.n); got != c.want {
			t.Errorf("DigitalRoot(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestDigitalRootProperty(t *testing.T) {
	// цифровой корень согласован со сравнением по модулю 9
	for n := 1; n < 1000; n++ {
		want := n % 9
		if want == 0 {
			want = 9
		}
		if got := DigitalRoot(n); got != want {
			t.Errorf("DigitalRoot(%d) = %d, want %d", n, got, want)
		}
	}
}
