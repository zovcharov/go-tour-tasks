package task2

import (
	"reflect"
	"testing"
)

func TestFibN(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{10, []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}},
		{1, []int{0}},
		{2, []int{0, 1}},
		{0, []int{}},
		{-5, []int{}},
	}
	for _, c := range cases {
		if got := FibN(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("FibN(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestFibAt(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{1, 1},
		{2, 1},
		{5, 5},
		{10, 55},
		{15, 610},
		{-1, -1},
	}
	for _, c := range cases {
		if got := FibAt(c.n); got != c.want {
			t.Errorf("FibAt(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestSumFib(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{1, 0},  // 0
		{5, 7},  // 0+1+1+2+3
		{10, 88}, // 0+1+1+2+3+5+8+13+21+34
		{-3, 0},
	}
	for _, c := range cases {
		if got := SumFib(c.n); got != c.want {
			t.Errorf("SumFib(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
