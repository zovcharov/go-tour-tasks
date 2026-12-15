package task1

import "testing"

func TestIntHalf(t *testing.T) {
	cases := []struct{ n, want int }{
		{7, 3},
		{8, 4},
		{-7, -3},
		{0, 0},
		{1, 0},
	}
	for _, c := range cases {
		if got := IntHalf(c.n); got != c.want {
			t.Errorf("IntHalf(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestFloatHalf(t *testing.T) {
	cases := []struct {
		n    int
		want float64
	}{
		{7, 3.5},
		{8, 4},
		{-7, -3.5},
		{0, 0},
		{1, 0.5},
	}
	for _, c := range cases {
		if got := FloatHalf(c.n); got != c.want {
			t.Errorf("FloatHalf(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
