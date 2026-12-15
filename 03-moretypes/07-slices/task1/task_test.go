package task1

import "testing"

func TestSum(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{1, 2, 3}, 6},
		{[]int{-1, 1}, 0},
		{[]int{100, 200, 300}, 600},
	}
	for _, c := range cases {
		if got := Sum(c.nums); got != c.want {
			t.Errorf("Sum(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

func TestAvg(t *testing.T) {
	cases := []struct {
		nums []int
		want float64
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{1, 2, 3}, 2},
		{[]int{1, 2}, 1.5},
		{[]int{-1, 1}, 0},
	}
	for _, c := range cases {
		if got := Avg(c.nums); got != c.want {
			t.Errorf("Avg(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}
