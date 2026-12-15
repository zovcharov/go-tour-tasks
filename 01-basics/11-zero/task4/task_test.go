package task4

import "testing"

func TestSumOf(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{1, 2, 3}, 6},
		{[]int{-1, 1}, 0},
		{[]int{10, -20, 30, -40}, -20},
		{[]int{100}, 100},
	}
	for _, c := range cases {
		if got := SumOf(c.nums...); got != c.want {
			t.Errorf("SumOf(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}
