package task5

import "testing"

func TestBinaryLength(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{-5, 0},
		{1, 1},
		{2, 2},
		{3, 2},
		{7, 3},
		{8, 4},
		{1023, 10},
		{1024, 11},
		{65535, 16},
	}
	for _, c := range cases {
		if got := BinaryLength(c.n); got != c.want {
			t.Errorf("BinaryLength(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestBinaryLengthPowerOfTwo(t *testing.T) {
	for k := 0; k < 30; k++ {
		if got := BinaryLength(1 << k); got != k+1 {
			t.Errorf("BinaryLength(1<<%d) = %d, want %d", k, got, k+1)
		}
	}
}
